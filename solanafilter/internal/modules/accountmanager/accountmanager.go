package accountmanager

import (
	"context"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"maps"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

const accBatchSize = 100

type AccountManager struct {
	solCli  *osolana.SolanaClient
	logger  *slog.Logger
	metrics *accountManagerMetrics

	reqCounter atomic.Uint64

	rsMu      sync.Mutex
	reqStates map[uint64]RequestState

	reqCh    chan *Request
	fetchCh  chan map[solana.PublicKey][]uint64
	resultCh chan *Result

	wg sync.WaitGroup
}

type Request struct {
	id       uint64
	callback func(resp map[solana.PublicKey][]byte)
	accounts []solana.PublicKey
}

type RequestState struct {
	callback   func(resp map[solana.PublicKey][]byte)
	accsData   map[solana.PublicKey][]byte
	accsNeeded int
}

type Result struct {
	accsReqs map[solana.PublicKey][]uint64
	accsData map[solana.PublicKey]*rpc.DataBytesOrJSON
}

func NewAccountManager(logger *slog.Logger, solCli *osolana.SolanaClient, cfg *config.AccountManager) *AccountManager {
	am := AccountManager{
		solCli:  solCli,
		logger:  logger,
		metrics: newAccountManagerMetrics(),

		reqStates: make(map[uint64]RequestState),
		reqCh:     make(chan *Request, 1000),
		fetchCh:   make(chan map[solana.PublicKey][]uint64, 1000),
		resultCh:  make(chan *Result, 1000),
	}

	if cfg.PollingFrequency == 0 {
		cfg.PollingFrequency = 1
	}

	go am.accountMapWorker(1000 * time.Millisecond / time.Duration(cfg.PollingFrequency))
	go am.fetchWorker()
	go am.resultWorker()

	return &am
}

func (am *AccountManager) GetAccounts(ctx context.Context, accounts []solana.PublicKey) (map[solana.PublicKey][]byte, error) {
	am.metrics.AccountsPerRequest.Observe(float64(len(accounts)))
	accountDatas := make(map[solana.PublicKey][]byte, len(accounts))

	reqCount := int(math.Ceil(float64(len(accounts)) / accBatchSize))
	respCh := make(chan map[solana.PublicKey][]byte, reqCount)
	defer func() {
		close(respCh)
	}()

	for i := range reqCount {
		accStart := i * accBatchSize
		accEnd := (i + 1) * accBatchSize
		if accEnd > len(accounts) {
			accEnd = len(accounts)
		}

		req := &Request{
			id: am.reqCounter.Add(1),
			callback: func(resp map[solana.PublicKey][]byte) {
				select {
				case <-ctx.Done():
					return
				default:
				}
				respCh <- resp
			},
			accounts: accounts[accStart:accEnd],
		}

		am.reqCh <- req
	}

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case res, ok := <-respCh:
			if !ok {
				return nil, ctx.Err()
			}
			maps.Copy(accountDatas, res)
			reqCount--
			if reqCount == 0 {
				return accountDatas, nil
			}
		}
	}
}

func (am *AccountManager) accountMapWorker(frequency time.Duration) {
	accs := make(map[solana.PublicKey][]uint64, accBatchSize)
	ticker := time.NewTicker(frequency)
	for {
		select {
		case <-ticker.C:
			if len(accs) != 0 {
				am.fetchCh <- accs
			}
			accs = make(map[solana.PublicKey][]uint64, accBatchSize)
		case req, ok := <-am.reqCh:
			if !ok {
				return
			}

			dedup := map[solana.PublicKey]struct{}{}

			for _, acc := range req.accounts {
				dedup[acc] = struct{}{}
			}

			am.rsMu.Lock()
			reqState := RequestState{
				callback:   req.callback,
				accsData:   make(map[solana.PublicKey][]byte, len(dedup)),
				accsNeeded: len(dedup),
			}
			am.reqStates[req.id] = reqState
			am.rsMu.Unlock()

			for acc := range dedup {
				if _, ok := accs[acc]; ok {
					if len(accs[acc]) != 0 && accs[acc][len(accs[acc])-1] == req.id {
						continue
					}
					accs[acc] = append(accs[acc], req.id)
				} else {
					accs[acc] = []uint64{req.id}
					if len(accs) == accBatchSize {
						am.fetchCh <- accs
						accs = make(map[solana.PublicKey][]uint64, accBatchSize)
					}
				}
			}
		}
	}
}

func (am *AccountManager) fetchWorker() {
	for accs := range am.fetchCh {
		am.metrics.AccountsPerFetch.Observe(float64(len(accs)))
		accsData := make(map[solana.PublicKey]*rpc.DataBytesOrJSON, len(accs))
		for acc := range accs {
			accsData[acc] = &rpc.DataBytesOrJSON{}
		}
		if err := am.solCli.GetMultipleAccountsDataRaw(
			context.Background(),
			accsData,
			&rpc.GetMultipleAccountsOpts{
				Encoding:   solana.EncodingBase64,
				Commitment: rpc.CommitmentConfirmed,
			}); err != nil {
			am.logger.Error("could not fetch multiple accounts raw data", "err", err)
			continue
		}

		am.resultCh <- &Result{
			accsReqs: accs,
			accsData: accsData,
		}
	}
}

func (am *AccountManager) resultWorker() {
	for res := range am.resultCh {
		am.rsMu.Lock()
		for acc, reqs := range res.accsReqs {
			for _, req := range reqs {
				rs, ok := am.reqStates[req]
				if !ok {
					continue
				}
				var body []byte
				if res.accsData[acc] != nil {
					body = res.accsData[acc].GetBinary()
				}
				rs.accsData[acc] = body
				if len(rs.accsData) == rs.accsNeeded {
					rs.callback(rs.accsData)
					delete(am.reqStates, req)
				}
			}
		}
		am.rsMu.Unlock()
	}
}
