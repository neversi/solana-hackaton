package ethreumsender

import (
	"context"
	"sync"
	"time"

	pb "github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"gitlab.owlidar.com/owl/scratch/pkg/bitcoin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Databus interface {
	ProduceEthereumTransaction(ctx context.Context, tx *pb.EthereumParsedTransaction) error
}

type Ethereum interface {
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
	Subscribe(ctx context.Context) (<-chan *types.Block, error)
	Connect() error
	Disconnect()
}

type EthereumSender struct {
	logger      scratchLogger.Logger
	databus     Databus
	eth         Ethereum
	cache       *bitcoin.MemPoolTrxCache
	workerCount int
}

func NewEthereumSender(ctx context.Context,
	logger scratchLogger.Logger,
	databus Databus,
	eth Ethereum,
	delay time.Duration,
	workerCount int,
) *EthereumSender {
	return &EthereumSender{
		logger:      logger,
		databus:     databus,
		eth:         eth,
		cache:       bitcoin.NewMemPoolTrxCache(ctx, delay),
		workerCount: workerCount,
	}
}

func (es *EthereumSender) Connect() error {
	return es.eth.Connect()
}

func (es *EthereumSender) Disconnect() {
	es.eth.Disconnect()
}

func (es *EthereumSender) Run(ctx context.Context) error {
	const fn = "Run"
	log := es.logger.GetSlogLogger().With("fn", fn)

	blockCh, err := es.eth.Subscribe(ctx)
	if err != nil {
		log.ErrorContext(ctx, "err:", err)
		return err
	}

	var wg sync.WaitGroup
	workerTransactionCh := make(chan *types.Transaction, es.workerCount)

	for i := 0; i < es.workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for transaction := range workerTransactionCh {
				es.processBlock(ctx, transaction)
			}
		}()
	}

	go func() {
		for block := range blockCh {
			for i := range block.Transactions() {
				es.logger.Info(ctx, "block number", block.Number().String())
				workerTransactionCh <- block.Transactions()[i]
			}
		}
	}()

	go func() {
		wg.Wait()
		close(workerTransactionCh)
	}()

	return nil
}

func (es *EthereumSender) processBlock(ctx context.Context, tx *types.Transaction) {
	const fn = "processBlock"
	log := es.logger.GetSlogLogger().With("fn", fn)

	if tx.To() == nil {
		return
	}

	if !es.cache.AddTransaction(tx.Hash().Hex()) {
		return
	}

	var (
		receipt *types.Receipt
		err     error
	)

	if len(tx.Data()) > 0 {
		receipt, err = es.eth.TransactionReceipt(ctx, tx.Hash())
		if err != nil {
			log.ErrorContext(ctx, "failed to get transactionReceipt:", err)
			return
		}
	}

	txParsed, err := convertTransactionToParsed(tx, receipt)
	if err != nil {
		log.ErrorContext(ctx, "failed to convert transaction to parsed:", err)
		return
	}

	if err = es.databus.ProduceEthereumTransaction(ctx, txParsed); err != nil {
		log.ErrorContext(ctx, "err:", err)
	}
}

func convertTransactionToParsed(tx *types.Transaction, receipt *types.Receipt) (*pb.EthereumParsedTransaction, error) {
	ethTx, err := transactionToPBTransaction(tx)
	if err != nil {
		return nil, err
	}

	return &pb.EthereumParsedTransaction{
		EthereumTransaction: ethTx,
		Receipt:             convertReceiptToPbReceipt(receipt),
	}, nil
}

func convertReceiptToPbReceipt(receipt *types.Receipt) *pb.Receipt {
	if receipt == nil {
		return nil
	}

	pbReceipt := new(pb.Receipt)
	pbReceipt.Type = uint32(receipt.Type)
	pbReceipt.PostState = receipt.PostState
	pbReceipt.Status = receipt.Status
	pbReceipt.CumulativeGasUsed = receipt.CumulativeGasUsed
	pbReceipt.TxHash = receipt.TxHash.Hex()
	pbReceipt.ContractAddress = receipt.ContractAddress.Hex()
	pbReceipt.GasUsed = receipt.GasUsed
	pbReceipt.BlobGasUsed = receipt.BlobGasUsed
	pbReceipt.BlockHash = receipt.BlockHash.Hex()
	pbReceipt.BlockNumber = receipt.BlockNumber.Uint64()
	pbReceipt.TransactionIndex = uint64(receipt.TransactionIndex)

	pbLogs := make([]*pb.Log, len(receipt.Logs))
	for i := range receipt.Logs {
		log := new(pb.Log)
		log.Address = receipt.Logs[i].Address.Hex()
		log.Data = receipt.Logs[i].Data
		log.BlockNumber = receipt.Logs[i].BlockNumber
		log.TxHash = receipt.Logs[i].TxHash.Hex()
		log.TxIndex = uint64(receipt.Logs[i].TxIndex)
		log.Removed = receipt.Logs[i].Removed

		topics := make([]string, len(receipt.Logs[i].Topics))
		for j := range receipt.Logs[i].Topics {
			topics[j] = receipt.Logs[i].Topics[j].Hex()
		}

		log.Topics = topics
		pbLogs[i] = log
	}
	pbReceipt.Logs = pbLogs
	return pbReceipt
}

func transactionToPBTransaction(tx *types.Transaction) (*pb.EthereumTransaction, error) {
	from, err := types.Sender(types.NewLondonSigner(tx.ChainId()), tx)
	if err != nil {
		return nil, err
	}

	return &pb.EthereumTransaction{
		Time:    timestamppb.New(tx.Time()),
		From:    from.String(),
		To:      tx.To().String(),
		Value:   tx.Value().Int64(),
		Input:   tx.Data(),
		TxHash:  tx.Hash().String(),
		ChainID: tx.ChainId().Int64(),
	}, nil
}
