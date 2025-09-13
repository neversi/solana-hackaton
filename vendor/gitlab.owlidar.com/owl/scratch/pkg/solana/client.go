package solana

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

var ErrWebsocketOff = errors.New("websocket is turned off")
var ErrNoAccountInfo = errors.New("no account info")

type metrics struct {
	TotalRequestedAccounts *prometheus.CounterVec
	TotalCachedAccounts    *prometheus.CounterVec
	TotalFetchedAccounts   *prometheus.CounterVec

	ObjectsPerRequest *prometheus.HistogramVec
}

type ServeType string

const (
	CacheServe ServeType = "cached"
	FetchServe ServeType = "fetched"
)

type Cluster struct {
	Name string
	RPC  string
	WS   string
}

type SolanaClientConfig struct {
	Cluster   Cluster
	WSEnabled bool
	RPS       int
}

// TODO add account cacher
type SolanaClient struct {
	logger *slog.Logger
	rcli   *rpc.Client
	wscli  *ws.Client

	metrics metrics

	accountCache cache.Cacher
}

func NewSolanaClient(logger scratchLogger.Logger, cfg SolanaClientConfig, accountCache cache.Cacher) (*SolanaClient, error) {
	cli := rpc.NewWithCustomRPCClient(rpc.NewWithRateLimit(cfg.Cluster.RPC, cfg.RPS))
	var wscli *ws.Client
	var err error

	if cfg.WSEnabled {
		wscli, err = ws.Connect(context.Background(), cfg.Cluster.WS)
		if err != nil {
			return nil, fmt.Errorf("could not create WS client: %w", err)
		}
	}

	metrics := metrics{
		ObjectsPerRequest: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Subsystem: "solana_client",
			Name:      "objects_per_request",
			Buckets:   []float64{1, 2, 4, 6, 10, 15, 20, 30, 40, 50},
		},
			[]string{"account_type", "serve_type"},
		),
		TotalRequestedAccounts: promauto.NewCounterVec(prometheus.CounterOpts{
			Subsystem: "solana_client",
			Name:      "total_requested_accounts",
		},
			[]string{"account_type"},
		),
		TotalCachedAccounts: promauto.NewCounterVec(prometheus.CounterOpts{
			Subsystem: "solana_client",
			Name:      "total_cached_accounts",
		},
			[]string{"account_type"},
		),

		TotalFetchedAccounts: promauto.NewCounterVec(prometheus.CounterOpts{
			Subsystem: "solana_client",
			Name:      "total_fetched_accounts",
		},
			[]string{"account_type"},
		),
	}

	return &SolanaClient{
		logger:       logger.GetSlogLogger().With("client", "solana"),
		rcli:         cli,
		wscli:        wscli,
		accountCache: accountCache,
		metrics:      metrics,
	}, nil
}

func (sc *SolanaClient) SubscribeBlock(
	ctx context.Context,
	// startSlot uint64,
	commitment rpc.CommitmentType,
	onNewBlock func(ctx context.Context, block *ws.BlockResult) error,
) error {
	if sc.wscli == nil {
		return ErrWebsocketOff
	}

	sl, err := sc.wscli.BlockSubscribe(
		ws.NewBlockSubscribeFilterAll(),
		&ws.BlockSubscribeOpts{
			Commitment:                     commitment,
			Encoding:                       solana.EncodingBase64,
			TransactionDetails:             rpc.TransactionDetailsFull,
			MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
		},
	)
	if err != nil {
		return nil
	}

	defer sl.Unsubscribe()

	for {
		select {
		case <-ctx.Done():
			sc.logger.DebugContext(ctx, "subscription closed")
			return nil
		default:
		}

		out, err := sl.Recv(ctx)
		if err != nil {
			return fmt.Errorf("error receiving block: %w", err)
		}

		if err := onNewBlock(ctx, out); err != nil {
			return fmt.Errorf("error onNewSlot: %w", err)
		}
	}
}

func (sc *SolanaClient) GetSlot(ctx context.Context, commitment rpc.CommitmentType) (uint64, error) {
	sc.logger.DebugContext(ctx, "get slot", "commitment", commitment)
	sl, err := sc.rcli.GetSlot(ctx, commitment)
	if err != nil {
		return 0, err
	}

	return sl, nil
}

func (sc *SolanaClient) SubscribeSlot(
	ctx context.Context,
	startSlot uint64,
	onNewSlot func(ctx context.Context, slot uint64) error,
) error {
	sc.logger.DebugContext(ctx, "subscribe slot", "startSlot", startSlot)
	if sc.wscli == nil {
		return ErrWebsocketOff
	}

	sl, err := sc.wscli.SlotSubscribe()
	if err != nil {
		return nil
	}

	defer sl.Unsubscribe()

	for {
		select {
		case <-ctx.Done():
			sc.logger.DebugContext(ctx, "subscription closed")
			return nil
		default:
		}

		out, err := sl.Recv(ctx)
		if err != nil {
			return fmt.Errorf("error receiving slot: %w", err)
		}

		if err := onNewSlot(ctx, out.Slot); err != nil {
			return fmt.Errorf("error onNewSlot: %w", err)
		}
	}
}

var retryInterval = 50 * time.Millisecond

func (sc *SolanaClient) GetBlock(ctx context.Context, slot uint64, commitment rpc.CommitmentType) (*rpc.GetBlockResult, error) {
	off := false

retry:
	out, err := sc.rcli.GetBlockWithOpts(
		ctx,
		slot,
		&rpc.GetBlockOpts{
			Encoding:                       solana.EncodingBase64,
			Rewards:                        &off,
			MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
			TransactionDetails:             rpc.TransactionDetailsFull,
			Commitment:                     commitment,
		})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, fmt.Errorf("error while getting block %d: %w", slot, err)
	}

	return out, nil
}

func (sc *SolanaClient) GetParsedBlock(ctx context.Context, slot uint64, commitment rpc.CommitmentType) (*rpc.GetParsedBlockResult, error) {
	off := false

retry:
	out, err := sc.rcli.GetParsedBlockWithOpts(
		ctx,
		slot,
		&rpc.GetBlockOpts{
			Encoding:                       solana.EncodingJSONParsed,
			Rewards:                        &off,
			MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
			TransactionDetails:             rpc.TransactionDetailsFull,
			Commitment:                     commitment,
		})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, fmt.Errorf("error while getting block %d: %w", slot, err)
	}

	return out, nil
}

func (sc *SolanaClient) GetProgramAccounts(
	ctx context.Context,
	program solana.PublicKey,
	filters []rpc.RPCFilter,
) (solana.PublicKeySlice, error) {
retry:
	out, err := sc.rcli.GetProgramAccountsWithOpts(
		ctx,
		program,
		&rpc.GetProgramAccountsOpts{
			Commitment: rpc.CommitmentFinalized,
			Encoding:   solana.EncodingBase64,
			Filters:    filters,
		},
	)
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, fmt.Errorf("error while fetching program accounts for %s: %w", program.String(), err)
	}

	accs := []solana.PublicKey{}

	for _, acc := range out {
		accs = append(accs, acc.Pubkey)
	}

	return accs, nil
}

func (sc *SolanaClient) Close(ctx context.Context) error {
	sc.rcli.Close()
	if sc.wscli != nil {
		sc.wscli.Close()
	}

	return nil
}

func (c *SolanaClient) FetchContract(ctx context.Context, address string) ([]byte, error) {
	body, err := c.GetProgramIdlJson(ctx, address)
	if err != nil {
		if errors.Is(err, ErrNoAccountInfo) ||
			errors.Is(err, rpc.ErrNotFound) {
			return []byte{}, nil
		}
		return nil, err
	}

	return body, nil
}

func readPublicKey(reader *bytes.Reader) (solana.PublicKey, error) {
	pubKey := [32]byte{}

	n, err := reader.Read(pubKey[:])
	if err != nil {
		return pubKey, err
	}
	if n != len(pubKey) {
		return pubKey, ErrInvalidAddress
	}
	return pubKey, nil
}

func readUint8(reader *bytes.Reader) (uint8, error) {
	var u8 uint8

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return u8, err
	}
	return u8, nil
}

func readBool(reader *bytes.Reader) (bool, error) {
	var u8 uint8

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return false, err
	}

	return u8 == 1, nil
}

func readUint16(reader *bytes.Reader) (uint16, error) {
	var u8 uint16

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return u8, err
	}
	return u8, nil
}

func readInt32(reader *bytes.Reader) (int32, error) {
	var u8 int32

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return u8, err
	}
	return u8, nil
}

func readUint64(reader *bytes.Reader) (uint64, error) {
	var u64 uint64

	if err := binary.Read(reader, binary.LittleEndian, &u64); err != nil {
		return u64, err
	}
	return u64, nil
}

func readUint128(reader *bytes.Reader) (*bin.Uint128, error) {
	data := make([]byte, 16)
	n, err := reader.Read(data)
	if err != nil {
		return nil, err
	}
	if n != 16 {
		return nil, errors.New("uint128 must be 16 bytes")
	}

	res := bin.NewUint128BigEndian()
	if err := res.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return nil, err
	}

	return res, nil

}
