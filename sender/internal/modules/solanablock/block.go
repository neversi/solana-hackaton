package solanablock

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/metrics"
	"github.com/redis/go-redis/v9"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

var ErrLockLocked = errors.New("lock is already held, try again")

type Databus interface {
	ProduceSolanaTransactions(ctx context.Context, txs []rpc.TransactionWithMeta) error
}

// BlockHandler handles new slots coming from solana blockchain
type BlockHandler struct {
	logger *slog.Logger

	redisCli *redis.Client

	databus Databus

	leader    *Leader
	commitKey string

	solCli *osolana.SolanaClient

	processing sync.Mutex
	canSend    bool
	lastSlot   uint64

	commitmentLevel rpc.CommitmentType

	lastErr chan error
}

// NewBlockHandler constructor
func NewBlockHandler(
	logger logger.Logger,
	cli *redis.Client,
	db Databus,
	solCli *osolana.SolanaClient,
	cfg config.SolanaSlot,
) (*BlockHandler, error) {

	commitmentLevel := config.GetCommitmentFromConfig(cfg.Commitment)

	bh := BlockHandler{
		logger:    logger.GetSlogLogger().With("service", "solana-slot-listener"),
		commitKey: cfg.CommitedSlotKey,
		redisCli:  cli,
		databus:   db,
		solCli:    solCli,

		commitmentLevel: commitmentLevel,

		lastErr:  make(chan error, 1),
		lastSlot: cfg.StartFrom,
	}

	if bh.lastSlot == 0 {
		lastSlot, err := bh.readSlot(context.Background())
		if err != nil {
			return nil, fmt.Errorf("could not read slot: %w", err)
		}
		if lastSlot == 0 {
			lastSlot = math.MaxUint64
		}
		bh.lastSlot = lastSlot
	}

	slotOnPromote := func() {
		bh.processing.Lock()
		defer bh.processing.Unlock()

		lastSlot, err := bh.readSlot(context.Background())
		if err != nil {
			bh.lastErr <- err
			return
		}

		metrics.SolanaSlotMetrics.LeaderReelectCounter.WithLabelValues().Inc()

		if lastSlot == 0 {
			lastSlot = math.MaxUint64
		}
		bh.lastSlot = lastSlot
		bh.canSend = true
	}

	slotOnDemote := func() {
		bh.processing.Lock()
		defer bh.processing.Unlock()

		bh.lastSlot = math.MaxUint64
		bh.canSend = false
	}

	slotOnError := func(err error) {
		bh.processing.Lock()
		defer bh.processing.Unlock()

		bh.lastSlot = math.MaxUint64
		bh.canSend = false
		bh.lastErr <- err
	}

	bh.leader = NewLeaderElection(logger, cli, cfg.LeaderKey, slotOnPromote, slotOnDemote, slotOnError)

	return &bh, nil
}

// Handler handles the new slot
func (bh *BlockHandler) Handler(ctx context.Context, block *ws.BlockResult) error {
	bh.logger.Info("block received", "slot", block.Value.Slot)
	return nil
	select {
	case leaderErr := <-bh.lastErr:
		return leaderErr
	default:
	}

	bh.processing.Lock()
	defer bh.processing.Unlock()

	if !bh.canSend {
		return nil
	}

	if block.Value.Err != nil {
		return nil
	}

	// TODO make a separate goroutine which will send old range slot
	// 1 minute (60000ms/400ms=150 slots) real time tolerance
	if bh.lastSlot != math.MaxUint64 && -block.Value.Slot-bh.lastSlot < 150 {
		go func(lastSlot uint64) {
			for ; lastSlot < block.Value.Slot; lastSlot++ {
				select {
				case <-ctx.Done():
					bh.logger.Info("producing stopped")
					bh.logger.Error(ctx.Err().Error())
					return
				default:
				}

				if err := bh.getAndSendBlock(ctx, lastSlot, bh.commitmentLevel); err != nil {
					bh.logger.Error("could not produce slot", "error", err)
					return
				}
			}
		}(bh.lastSlot)
		bh.lastSlot = math.MaxUint64
	}

	if err := bh.sendBlock(ctx, block.Value.Slot, block.Value.Block); err != nil {
		return fmt.Errorf("could not produce slot: %w", err)
	}

	if err := bh.commitSlot(context.Background(), block.Value.Slot); err != nil {
		return fmt.Errorf("could not commit slot: %w", err)
	}

	return nil
}

func (bh *BlockHandler) getAndSendBlock(ctx context.Context, slot uint64, commitment rpc.CommitmentType) error {
	return nil
	bh.logger.Info("received slot info", "slot", slot)
	res, err := bh.solCli.GetBlock(ctx, slot, bh.commitmentLevel)
	if err != nil {
		if errors.Is(err, rpc.ErrNotConfirmed) || errors.Is(err, rpc.ErrNotFound) || strings.Contains(err.Error(), "not available for slot") {
			return nil
		}
		bh.logger.Error("block retrieve error", "slot", slot, "err", err)
		return fmt.Errorf("could not retrieve block: %w", err)
	}

	filteredTxs := []rpc.TransactionWithMeta{}

	for i := range res.Transactions {
		if res.Transactions[i].Meta.Err != nil {
			continue
		}
		filteredTxs = append(filteredTxs, res.Transactions[i])
	}

	bh.logger.Debug("producing txs to broker", "slot", slot, "len(txs)", len(res.Transactions))
	if err := bh.databus.ProduceSolanaTransactions(ctx, filteredTxs); err != nil {
		bh.logger.Error("block produce error", "slot", slot, "err", err)
		return fmt.Errorf("could not produce txs from block: %w", err)
	}

	bh.logger.Debug("produced txs to broker", "slot", slot, "len(txs)", len(res.Transactions))
	return nil
}

func (bh *BlockHandler) sendBlock(ctx context.Context, slot uint64, block *rpc.GetBlockResult) error {
	bh.logger.Info("sending block", "slot", slot)
	return nil
	filteredTxs := []rpc.TransactionWithMeta{}

	for i := range block.Transactions {
		if block.Transactions[i].Meta.Err != nil {
			continue
		}

		tx, err := block.Transactions[i].GetTransaction()
		if err != nil {
			return err
		}

		if tx.Message.AccountKeys.Contains(solana.VoteProgramID) {
			continue
		}
		filteredTxs = append(filteredTxs, block.Transactions[i])
	}

	bh.logger.Debug("producing txs to broker", "slot", slot, "len(txs)", len(block.Transactions))
	if err := bh.databus.ProduceSolanaTransactions(ctx, filteredTxs); err != nil {
		bh.logger.Error("block produce error", "slot", slot, "err", err)
		return fmt.Errorf("could not produce txs from block: %w", err)
	}

	bh.logger.Debug("produced txs to broker", "slot", slot, "len(txs)", len(block.Transactions))
	return nil
}

const lockTTL = 5 * time.Second
const retriesCount = 5

func (bh *BlockHandler) commitSlot(ctx context.Context, slot uint64) error {
	lockKey := "lock:" + bh.commitKey
	lockValue := "commit"
	retriesCount := 0
retry:
	acquired, err := bh.redisCli.SetNX(ctx, lockKey, lockValue, lockTTL).Result()
	if err != nil {
		return fmt.Errorf("could not acquire lock: %w", err)
	}

	if !acquired {
		bh.logger.Info("lock is already held")
		retriesCount++
		if retriesCount > 5 {
			return ErrLockLocked
		}
		time.Sleep(500 * time.Millisecond)
		goto retry
	}

	defer bh.releaseLock(lockKey, lockValue)

	err = bh.redisCli.Set(ctx, bh.commitKey, slot, 0).Err()
	if err != nil {
		return fmt.Errorf("could not write value: %w", err)
	}

	bh.logger.Info("slot commited", "slot", slot)

	return nil
}

func (bh *BlockHandler) readSlot(ctx context.Context) (uint64, error) {
	lockKey := "lock:" + bh.commitKey
	lockValue := "read"

	acquired, err := bh.redisCli.SetNX(ctx, lockKey, lockValue, lockTTL).Result()
	if err != nil {
		return 0, fmt.Errorf("error acquiring lock: %w", err)
	}
	if !acquired {
		bh.logger.Info("lock is already held")
		return 0, ErrLockLocked
	}

	defer bh.releaseLock(lockKey, lockValue) // Ensure lock is released

	// Perform the read operation
	res := bh.redisCli.Get(ctx, bh.commitKey)
	if res.Err() == redis.Nil {
		return 0, nil
	} else if res.Err() != nil {
		return 0, fmt.Errorf("error reading data: %w", err)
	}

	val, err := res.Uint64()
	if err != nil {
		return 0, fmt.Errorf("invalid value in the key: %w", err)
	}

	return val, nil
}

func (bh *BlockHandler) releaseLock(lockKey, expectedValue string) {
	val, err := bh.redisCli.Get(context.Background(), lockKey).Result()
	if err == redis.Nil {
		return // Lock does not exist
	} else if err != nil {
		bh.logger.Error("check lock while release", "err", err)
		return
	}

	// Ensure only the owner can release the lock
	if val == expectedValue {
		bh.redisCli.Del(context.Background(), lockKey)
		bh.logger.Debug("lock released")
	}
}

// Close closer
func (bh *BlockHandler) Close(_ context.Context) error {
	bh.processing.Lock()
	defer bh.processing.Unlock()
	bh.canSend = false

	if err := bh.leader.Stop(); err != nil {
		return fmt.Errorf("error stopping leader election: %w", err)
	}

	return nil
}
