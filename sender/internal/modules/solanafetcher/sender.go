package solanafetcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	pb "github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

// base64 encoded
type Databus interface {
	ProduceSolanaTransactions(ctx context.Context, txs []rpc.TransactionWithMeta) error
	ProduceSolanaParsedTransactions(ctx context.Context, txs []rpc.ParsedTransactionWithMeta) error
}

type BlockHandler struct {
	logger *slog.Logger

	solCli *osolana.SolanaClient

	db         Databus
	commitment rpc.CommitmentType

	startSlot uint64

	reqCh       chan pb.SolanaSlot
	workerCount int

	wg sync.WaitGroup
}

func NewBlockHandler(logger logger.Logger, db Databus, solCli *osolana.SolanaClient, cfg config.SolanaFetcher) *BlockHandler {
	return &BlockHandler{
		logger:      logger.GetSlogLogger().With("service", "solana-block-fetcher"),
		solCli:      solCli,
		commitment:  config.GetCommitmentFromConfig(cfg.Commitment),
		db:          db,
		workerCount: cfg.WorkerCount,
		reqCh:       make(chan pb.SolanaSlot, cfg.WorkerCount),
	}
}

func (bh *BlockHandler) Handle(ctx context.Context, slotInfo pb.SolanaSlot) error {
	bh.reqCh <- slotInfo
	return nil
}

func (bh *BlockHandler) Close(_ context.Context) error {
	bh.wg.Wait()
	close(bh.reqCh)
	return nil
}

func (bh *BlockHandler) Run(ctx context.Context, parsed bool) error {
	errCh := make(chan error, bh.workerCount)
	defer close(errCh)
	for i := 0; i < bh.workerCount; i++ {
		bh.wg.Add(1)
		go bh.worker(ctx, bh.reqCh, parsed, errCh)
	}
	done := make(chan struct{}, 1)
	go func() {
		bh.wg.Done()
		done <- struct{}{}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
			return nil
		case err := <-errCh:
			bh.logger.Error("block fetching error", "err", err)
		}
	}
}

func (bh *BlockHandler) worker(ctx context.Context, reqCh chan pb.SolanaSlot, parsed bool, errCh chan error) {
	defer bh.wg.Done()

	var handleBlock func(ctx context.Context, slotInfo pb.SolanaSlot) error
	if parsed {
		handleBlock = bh.handleParsed
	} else {
		handleBlock = bh.handle
	}

	for req := range reqCh {
		if ctx.Err() != nil {
			select {
			case errCh <- ctx.Err():
			default:
			}
			return
		}

		if err := handleBlock(ctx, req); err != nil {
			select {
			case errCh <- err:
			default:
			}
			return
		}
	}
}

const retriesCount = 2

func (bh *BlockHandler) handle(ctx context.Context, slotInfo pb.SolanaSlot) error {
	bh.logger.Debug("received slot info", "slot", slotInfo.Slot)
	retries := 0
retry:
	res, err := bh.solCli.GetBlock(ctx, slotInfo.GetSlot(), bh.commitment)
	if err != nil {
		code, ok := osolana.RetrieveCodeFromError(err)
		if !ok && !errors.Is(err, rpc.ErrNotConfirmed) {
			bh.logger.Error("unknown error", "err", err.Error(), "slot", slotInfo.Slot)
			return nil
		}
		if errors.Is(err, rpc.ErrNotConfirmed) ||
			code == osolana.BlockNotAvailable ||
			code == osolana.BlockNotYetAvailable {
			bh.logger.Warn("waiting block availability...", "code", code, "slot", slotInfo.Slot)
			time.Sleep(500 * time.Millisecond)
			retries++
			if code == osolana.BlockNotYetAvailable && retries < retriesCount+2 {
				goto retry
			} else if retries < retriesCount {
				goto retry
			}

			bh.logger.Warn("skipping block", "code", code, "slot", slotInfo.Slot)
			return nil
		}
		bh.logger.Error("block retrieve error", "err", err, "slot", slotInfo.GetSlot())
		return nil
	}

	filteredTxs := []rpc.TransactionWithMeta{}

	for i := range res.Transactions {
		if res.Transactions[i].Meta.Err != nil {
			continue
		}

		tx, err := res.Transactions[i].GetTransaction()
		if err != nil {
			return err
		}

		if tx.Message.AccountKeys.Contains(solana.VoteProgramID) {
			continue
		}
		res.Transactions[i].Slot = slotInfo.GetSlot()
		filteredTxs = append(filteredTxs, res.Transactions[i])
	}

	if err := bh.db.ProduceSolanaTransactions(ctx, filteredTxs); err != nil {
		bh.logger.Error("block produce error", "slot", slotInfo.GetSlot(), "err", err)
		return fmt.Errorf("could not produce txs from block: %w", err)
	}

	bh.logger.Info("produced txs to broker",
		"slot", slotInfo.Slot,
		"len(txs)", len(res.Transactions),
		"len(filtered)", len(filteredTxs))
	return nil
}

func (bh *BlockHandler) handleParsed(ctx context.Context, slotInfo pb.SolanaSlot) error {
	bh.logger.Debug("received slot info", "slot", slotInfo.Slot)
	retries := 0
retry:
	res, err := bh.solCli.GetParsedBlock(ctx, slotInfo.GetSlot(), bh.commitment)
	if err != nil {
		code, ok := osolana.RetrieveCodeFromError(err)
		if !ok && !errors.Is(err, rpc.ErrNotConfirmed) {
			bh.logger.Error("unknown error", "err", err.Error(), "slot", slotInfo.Slot)
			return nil
		}
		if errors.Is(err, rpc.ErrNotConfirmed) ||
			code == osolana.BlockNotAvailable ||
			code == osolana.BlockNotYetAvailable {
			bh.logger.Warn("waiting block availability...", "code", code, "slot", slotInfo.Slot)
			time.Sleep(500 * time.Millisecond)
			retries++
			if code == osolana.BlockNotYetAvailable && retries < retriesCount+2 {
				goto retry
			} else if retries < retriesCount {
				goto retry
			}

			bh.logger.Warn("skipping block", "code", code, "slot", slotInfo.Slot)
			return nil
		}
		bh.logger.Error("block retrieve error", "err", err, "slot", slotInfo.GetSlot())
		return nil
	}

	filteredTxs := []rpc.ParsedTransactionWithMeta{}

	for i := range res.Transactions {
		if res.Transactions[i].Meta.Err != nil {
			continue
		}

		voteProgramExists := false
		for _, acc := range res.Transactions[i].Transaction.Message.AccountKeys {
			if acc.PublicKey.Equals(solana.VoteProgramID) {
				voteProgramExists = true
				break
			}
		}
		if voteProgramExists {
			continue
		}

		res.Transactions[i].Slot = slotInfo.GetSlot()
		filteredTxs = append(filteredTxs, res.Transactions[i])
	}

	if err := bh.db.ProduceSolanaParsedTransactions(ctx, filteredTxs); err != nil {
		bh.logger.Error("block produce error", "slot", slotInfo.GetSlot(), "err", err)
		return fmt.Errorf("could not produce txs from block: %w", err)
	}

	bh.logger.Info("produced txs to broker",
		"slot", slotInfo.Slot,
		"len(txs)", len(res.Transactions),
		"len(filtered)", len(filteredTxs))
	return nil
}
