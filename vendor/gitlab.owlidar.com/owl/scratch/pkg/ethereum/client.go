package ethereum

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"sync/atomic"
	"time"

	estype "gitlab.owlidar.com/owl/scratch/pkg/ethereum/types"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethclient/gethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

type EthClientConfig struct {
	ApiURL         string
	ConnectionType estype.SubscribeType
	TickerTime     time.Duration
}

type BlockchainClient struct {
	logger              scratchLogger.Logger
	client              *ethclient.Client
	geth                *gethclient.Client
	lock                *sync.Mutex
	previousBlockNumber atomic.Uint64
	isConnected         bool
	cfg                 EthClientConfig
	blockCh             chan *types.Block
	memTransactions     chan *types.Transaction
	sub                 ethereum.Subscription
	rpcSub              *rpc.ClientSubscription
}

func NewBlockchainClient(logger scratchLogger.Logger, cfg EthClientConfig) *BlockchainClient {
	return &BlockchainClient{
		logger:              logger,
		lock:                &sync.Mutex{},
		previousBlockNumber: atomic.Uint64{},
		cfg:                 cfg,
		blockCh:             make(chan *types.Block),
		memTransactions:     make(chan *types.Transaction),
	}
}

func (bc *BlockchainClient) Connect() error {
	bc.lock.Lock()
	defer bc.lock.Unlock()
	if bc.isConnected {
		return nil
	}

	client, err := ethclient.Dial(bc.cfg.ApiURL)
	if err != nil {
		return err
	}

	bc.geth = gethclient.New(client.Client())

	bc.isConnected = true
	bc.client = client
	return nil
}

func (bc *BlockchainClient) Disconnect() {
	bc.lock.Lock()
	defer bc.lock.Unlock()
	if !bc.isConnected || bc.client == nil {
		bc.isConnected = false
		return
	}
	bc.client.Close()
	bc.client = nil
}

func (bc *BlockchainClient) IsConnected() bool {
	bc.lock.Lock()
	defer bc.lock.Unlock()
	return bc.isConnected
}

func (bc *BlockchainClient) SubscribeFilterLogs(
	ctx context.Context,
	addresses []common.Address,
	topics [][]common.Hash,
	outCh chan types.Log,
) (ethereum.Subscription, error) {
	q := ethereum.FilterQuery{
		Addresses: addresses,
		Topics:    topics,
	}
	return bc.client.SubscribeFilterLogs(ctx, q, outCh)
}

func (bc *BlockchainClient) SubscribeNewHead(ctx context.Context, headerCh chan *types.Header) (ethereum.Subscription, error) {
	return bc.client.SubscribeNewHead(ctx, headerCh)
}

func (bc *BlockchainClient) ContractsLog(ctx context.Context, addresses []common.Address) ([]types.Log, error) {
	q := ethereum.FilterQuery{
		Addresses: addresses,
	}
	return bc.client.FilterLogs(ctx, q)
}

func (bc *BlockchainClient) BlockNumber(ctx context.Context) (uint64, error) {
	return bc.client.BlockNumber(ctx)
}

func (bc *BlockchainClient) BlockByNumber(ctx context.Context, number *big.Int) (*types.Block, error) {
	return bc.client.BlockByNumber(ctx, number)
}

func (bc *BlockchainClient) SubscribeHead(ctx context.Context, headerCh chan *types.Header) (ethereum.Subscription, error) {
	return bc.client.SubscribeNewHead(ctx, headerCh)
}

func (bc *BlockchainClient) Subscribe(ctx context.Context) (<-chan *types.Block, error) {
	switch bc.cfg.ConnectionType {
	case estype.WSSubscriptionType:
		err := bc.runWS(ctx)
		return bc.blockCh, err
	case estype.HTTP:
		bc.runHttp(ctx)
		return bc.blockCh, nil
	}

	return nil, ErrorWrongSubscriptionType
}

func (bc *BlockchainClient) Unsubscribe() {
	if bc.sub != nil {
		bc.sub.Unsubscribe()
	}

	bc.client.Close()
	close(bc.blockCh)
}

func (bc *BlockchainClient) runHttp(ctx context.Context) {
	const fn = "runHttp"
	log := bc.logger.GetSlogLogger().With("fn", fn)

	header, err := bc.client.HeaderByNumber(ctx, nil)
	if err != nil {
		log.ErrorContext(ctx, "failed to get block number", "err:", err.Error())
		return
	}
	bc.previousBlockNumber.Store(header.Number.Uint64())

	ticker := time.NewTicker(bc.cfg.TickerTime)
	go func() {
		for {
			select {
			case <-ticker.C:
				header, err := bc.client.HeaderByNumber(ctx, nil)
				if err != nil {
					log.ErrorContext(ctx, "failed to get block number", "err:", err.Error())
					continue
				}
				blockNumber := header.Number.Uint64()

				block, err := bc.BlockByNumber(ctx, big.NewInt(int64(blockNumber))) //nolint:gosec
				if err != nil {
					log.ErrorContext(ctx, "failed to get block by number", "err:", err.Error())
					continue
				}

				lastBlockNumber := bc.previousBlockNumber.Load()
				if lastBlockNumber == blockNumber {
					bc.blockCh <- block
					continue
				}

				if lastBlockNumber+1 < blockNumber {
					for i := lastBlockNumber + 1; i < blockNumber; i++ {
						missingBlock, err := bc.BlockByNumber(ctx, big.NewInt(int64(i)))
						if err != nil {
							log.ErrorContext(ctx, "failed to get missing block", "block", i, "err", err.Error())
							continue
						}
						bc.blockCh <- missingBlock
					}
				}

				bc.previousBlockNumber.Store(blockNumber)
				bc.blockCh <- block
			case <-ctx.Done():
				ticker.Stop()
				bc.client.Close()
				close(bc.blockCh)
				return
			}
		}
	}()
}

func (bc *BlockchainClient) runWS(ctx context.Context) error {
	const fn = "runWS"
	log := bc.logger.GetSlogLogger().With("fn", fn)

	headerCh := make(chan *types.Header)
	sub, err := bc.SubscribeHead(ctx, headerCh)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-sub.Err():
				sub.Unsubscribe()
				bc.client.Close()
				close(bc.blockCh)
				return
			case header := <-headerCh:
				block, err := bc.BlockByNumber(ctx, header.Number)
				if err != nil {
					log.ErrorContext(ctx, "failed to get block by number", "err:", err.Error())
					continue
				}

				bc.blockCh <- block
			case <-ctx.Done():
				sub.Unsubscribe()
				bc.client.Close()
				close(bc.blockCh)
				return
			}
		}
	}()

	bc.sub = sub
	return nil
}

func (bc *BlockchainClient) GetTxByHash(ctx context.Context, txHash string) (*types.Transaction, bool, error) {
	return bc.client.TransactionByHash(ctx, common.HexToHash(txHash))
}

func (bc *BlockchainClient) GetBlockByHeight(ctx context.Context, blockHeight uint64) (*types.Block, error) {
	return bc.client.BlockByNumber(ctx, big.NewInt(int64(blockHeight))) //nolint:gosec
}

func (bc *BlockchainClient) GetDexTransfers(ctx context.Context, txHash string, dexAbi abi.ABI) ([]TransferEvent, map[string]map[common.Address]*big.Int, error) {
	tx, _, err := bc.client.TransactionByHash(ctx, common.HexToHash(txHash))
	if err != nil {
		return nil, nil, err
	}

	receipt, err := bc.client.TransactionReceipt(ctx, tx.Hash())
	if err != nil {
		return nil, nil, err
	}

	inputData := tx.Data()
	if len(inputData) < 4 {
		return nil, nil, errors.New("invalid transaction input data")
	}
	method, err := dexAbi.MethodById(inputData[:4])
	if err != nil {
		return nil, nil, err
	}

	args := make(map[string]interface{})
	err = method.Inputs.UnpackIntoMap(args, inputData[4:])
	if err != nil {
		return nil, nil, err
	}

	// all transfers
	transfers, err := parseTransferEvents(receipt)
	if err != nil {
		return nil, nil, err
	}

	// pure transfers
	netTransfers := computeNetTransfers(transfers)

	return transfers, netTransfers, nil
}

func (bc *BlockchainClient) CheckContract(ctx context.Context, address common.Address) ([]byte, error) {
	b, err := bc.client.CodeAt(ctx, address, nil)
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (bc *BlockchainClient) GetSymbol(ctx context.Context, address common.Address) (string, error) {
	symbolData, err := tokenInfoErc20.Pack("symbol")
	if err != nil {
		return "", err
	}

	msg := ethereum.CallMsg{
		To:   &address,
		Data: symbolData,
	}
	symbolResult, err := bc.client.CallContract(ctx, msg, nil)
	if err != nil {
		return "", err
	}

	var symbol string
	err = tokenInfoErc20.UnpackIntoInterface(&symbol, "symbol", symbolResult)
	if err != nil {
		return "", err
	}

	return symbol, nil
}

func (bc *BlockchainClient) GetDecimal(ctx context.Context, address common.Address) (uint8, error) {
	decimalsData, err := tokenInfoErc20.Pack("decimals")
	if err != nil {
		return 0, err
	}
	msg := ethereum.CallMsg{
		To:   &address,
		Data: decimalsData,
	}

	decimalsResult, err := bc.client.CallContract(ctx, msg, nil)
	if err != nil {
		return 0, err
	}

	var decimals uint8
	err = tokenInfoErc20.UnpackIntoInterface(&decimals, "decimals", decimalsResult)
	if err != nil {
		return 0, err
	}

	return decimals, nil
}

func (bc *BlockchainClient) GetTokenInfo(ctx context.Context, tokenAddress common.Address) (string, uint8, error) {
	symbol, err := bc.GetSymbol(ctx, tokenAddress)
	if err != nil {
		return "", 0, err
	}

	decimals, err := bc.GetDecimal(ctx, tokenAddress)
	if err != nil {
		return "", 0, err
	}

	return symbol, decimals, nil
}

func (bc *BlockchainClient) GetTransferReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	receipt, err := bc.client.TransactionReceipt(ctx, txHash)
	if err != nil {
		return nil, err
	}

	return receipt, nil
}

func (bc *BlockchainClient) GetTransfers(
	ctx context.Context,
	data []byte,
	txHash common.Hash,
	rawAbi abi.ABI,
) ([]TransferEvent, error) {
	if len(data) < 4 {
		return nil, errors.New("invalid transaction input data")
	}

	method, err := rawAbi.MethodById(data[:4])
	if err != nil {
		return nil, err
	}

	args := make(map[string]interface{})
	err = method.Inputs.UnpackIntoMap(args, data[4:])
	if err != nil {
		return nil, err
	}

	receipt, err := bc.client.TransactionReceipt(ctx, txHash)
	if err != nil {
		return nil, err
	}

	// all transfers
	return parseTransferEvents(receipt)
}

func (bc *BlockchainClient) SubscribePendingTransactionsWorkerPool(ctx context.Context, workersCount uint8) (<-chan *types.Transaction, error) {
	const fn = "SubscribePendingTransactionsWorkerPool"
	log := bc.logger.GetSlogLogger().With("fn", fn)

	txHashCh := make(chan common.Hash, workersCount)
	result := make(chan *types.Transaction, workersCount)
	wg := &sync.WaitGroup{}
	for _ = range workersCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for txHash := range txHashCh {
				tx, _, err := bc.client.TransactionByHash(ctx, txHash)
				if err != nil {
					log.ErrorContext(ctx, "failed to get tx", "err:", err.Error())
					continue
				}
				result <- tx
			}
		}()
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	return result, nil
}

func (bc *BlockchainClient) SubscribeFullPendingTransactions(ctx context.Context) (chan *types.Transaction, error) {
	sub, err := bc.geth.SubscribeFullPendingTransactions(ctx, bc.memTransactions)
	if err != nil {
		return nil, err
	}
	bc.rpcSub = sub

	return bc.memTransactions, nil
}

func (bc *BlockchainClient) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	return bc.client.TransactionReceipt(ctx, txHash)
}

func (bc *BlockchainClient) UniswapAmountOut(ctx context.Context, amountIn *big.Int, path []common.Address) ([]*big.Int, error) {
	const amountOut = "getAmountsOut"
	callData, err := uniswapAbi.Pack(amountOut, amountIn, path)
	if err != nil {
		return nil, err
	}

	msg := ethereum.CallMsg{
		To:   &UniswapAddress,
		Data: callData,
	}

	data, err := bc.client.CallContract(ctx, msg, nil)
	if err != nil {
		return nil, err
	}

	var amounts []*big.Int
	err = uniswapAbi.UnpackIntoInterface(&amounts, amountOut, data)
	if err != nil {
		return nil, err
	}

	return amounts, nil
}
