package bitcoin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goccy/go-json"

	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

var (
	ErrCreateRequestFailed = errors.New("create request failed")
	ErrDoRequestFailed     = errors.New("do request failed")
	ErrReadResponseFailed  = errors.New("read response failed")
	ErrDeserializeFailed   = errors.New("deserialize data failed")
)

type BtcClientConfig struct {
	ApiURL           string
	BlockReadDelay   time.Duration
	MemPoolReadDelay time.Duration
	CacheCleanDelay  time.Duration
}

type BlockchainClient struct {
	logger              scratchlogger.Logger
	client              *http.Client
	config              BtcClientConfig
	previousBlockNumber atomic.Uint64
	BlockCh             chan *LatestBlock
	MemPoolTxsCh        chan *Transaction
	once                sync.Once
	memPoolCache        *MemPoolTrxCache
	LatestBlockHash     *LatestBlockHash
	mu                  *sync.Mutex
}

func NewBlockchainClient(context context.Context, logger scratchlogger.Logger, config BtcClientConfig) *BlockchainClient {
	return &BlockchainClient{
		logger:              logger,
		client:              &http.Client{},
		config:              config,
		BlockCh:             make(chan *LatestBlock),
		MemPoolTxsCh:        make(chan *Transaction),
		previousBlockNumber: atomic.Uint64{},
		memPoolCache:        NewMemPoolTrxCache(context, config.CacheCleanDelay),
		mu:                  &sync.Mutex{},
	}
}

func (bc *BlockchainClient) SubscribeToBlock(ctx context.Context) <-chan *LatestBlock {
	bc.subscribeByHTTP(ctx)
	return bc.BlockCh
}

func (bc *BlockchainClient) SubscribeToMemPool(ctx context.Context) <-chan *Transaction {
	bc.subscribeToMemPool(ctx)
	return bc.MemPoolTxsCh
}

func (bc *BlockchainClient) subscribeByHTTP(ctx context.Context) {
	ticker := time.NewTicker(bc.config.BlockReadDelay)

	go func() {
		for {
			select {
			case <-ticker.C:
				latestBlockHash, err := bc.getLatestBlockHash(ctx)
				if err != nil {
					bc.logger.Error(ctx, err.Error())
				}

				if latestBlockHash != nil && latestBlockHash == bc.LatestBlockHash {
					continue
				}

				bc.mu.Lock()

				bc.LatestBlockHash = latestBlockHash

				bc.mu.Unlock()

				latestBlock, err := bc.GetBlockByHash(ctx, latestBlockHash.Hash)
				if err != nil {
					bc.logger.Error(ctx, err.Error())
					continue
				}

				bc.BlockCh <- &latestBlock
			case <-ctx.Done():
				ticker.Stop()
				bc.Unsubscribe()
				bc.logger.Error(ctx, "context done", ctx.Err())
				return
			}
		}
	}()
}

func (bc *BlockchainClient) subscribeToMemPool(ctx context.Context) {
	ticker := time.NewTicker(bc.config.MemPoolReadDelay)

	go func() {
		for {
			select {
			case <-ticker.C:
				txs, err := bc.GetMemPoolTransactions(ctx)
				if err != nil {
					bc.logger.Error(ctx, err.Error())
					continue
				}
				for _, v := range txs.Txs {
					if bc.memPoolCache.IsDuplicate(v.Hash) {
						continue
					}
					bc.memPoolCache.AddTransaction(v.Hash)
					bc.MemPoolTxsCh <- &v
				}
			case <-ctx.Done():
				ticker.Stop()
				bc.Unsubscribe()
				bc.logger.Error(ctx, "context done", ctx.Err())
				return

			}
		}
	}()
}

func (bc *BlockchainClient) Unsubscribe() {
	bc.close()
}

func (bc *BlockchainClient) getLatestBlockHash(ctx context.Context) (*LatestBlockHash, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/latestblock", bc.config.ApiURL), nil)

	if err != nil {
		return nil, err
	}

	res, err := bc.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	dataBytes, err := io.ReadAll(res.Body)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	var latestBlockHash = &LatestBlockHash{}

	if err = latestBlockHash.ParseBytes(dataBytes); err != nil {
		return nil, err
	}

	return latestBlockHash, nil
}

func (bc *BlockchainClient) GetMemPoolTransactions(ctx context.Context) (*Transactions, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/unconfirmed-transactions?format=json", bc.config.ApiURL), nil)

	if err != nil {
		return nil, err
	}

	res, err := bc.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	dataBytes, err := io.ReadAll(res.Body)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	var txs = &Transactions{}
	if err = txs.ParseBytes(dataBytes); err != nil {
		return nil, err
	}

	return txs, nil
}

func (bc *BlockchainClient) close() {
	bc.once.Do(func() {
		close(bc.BlockCh)
	})
}

func (bc *BlockchainClient) GetBlockByHash(ctx context.Context, hash string) (lb LatestBlock, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/rawblock/%s", bc.config.ApiURL, hash), nil)

	if err != nil {
		err = ErrCreateRequestFailed
		return
	}

	res, err := bc.client.Do(request)
	if err != nil {
		err = ErrDoRequestFailed
		return
	}

	if res.Body == nil {
		err = ErrReadResponseFailed
		return
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil && !errors.Is(err, io.EOF) {
		return
	}

	err = json.Unmarshal(bodyBytes, &lb)
	if err != nil {
		err = ErrDeserializeFailed
		return
	}
	return
}
