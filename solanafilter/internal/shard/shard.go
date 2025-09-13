package shard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/sync/errgroup"
)

type Databus interface {
	ProduceSolanaResults(ctx context.Context, txs []any) error
}

// ResultMeta - for information purpose
type ResultMeta interface {
	model.Swap | model.Transfer | model.TokenTransfer
}

type TxFilter struct {
	logger *slog.Logger

	cancel context.CancelFunc

	db Databus

	accountPoller *accountpoller.AccountPoller

	jobChs       []chan *Job
	batchSize    int
	workersCount int
}

type Result struct {
	Data []any
	Err  error
}

func NewTxFilter(
	logger *slog.Logger,
	db Databus,
	cfg config.SolanaTxFilter,
) *TxFilter {
	tf := TxFilter{
		logger:       logger.With("service", "solana-tx-filter"),
		db:           db,
		batchSize:    cfg.Kafka.SolanaTransactionBatchSize,
		workersCount: cfg.WorkersCount,
	}

	return &tf
}

func wrapStage(ctx context.Context, recvCh, sendCh chan *Job, stage Stager) func() error {
	return func() error {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				StageMetricsInstance.StageQueueLength.WithLabelValues(stage.Name).Set(float64(len(recvCh)))
			case job, ok := <-recvCh:
				if !ok {
					return nil
				}

				if job.Err != nil {
					sendCh <- job
					continue
				}

				StageMetricsInstance.TxProcessingDuration.WithLabelValues(stage.Name).Observe(time.Since(job.acceptedTime).Seconds())
				job.acceptedTime = time.Now()

				func() {
					defer func() {
						if r := recover(); r != nil {
							job.Err = fmt.Errorf("%v", r)
							sendCh <- job
						}
					}()
					stage.Stage(ctx, job, sendCh)
				}()
			}
		}
	}
}

func (tf *TxFilter) Run(ctx context.Context, stages ...Stager) error {
	if len(stages) == 0 {
		return errors.New("no stages provided")
	}

	workersGroup, ectx := errgroup.WithContext(ctx)
	workersGroup.SetLimit(tf.workersCount * (len(stages) + 1))

	for _ = range stages {
		tf.jobChs = append(tf.jobChs, make(chan *Job, 2*tf.batchSize))
	}

	tf.jobChs = append(tf.jobChs, make(chan *Job, 2*tf.batchSize))

	for i, stage := range stages {
		for j := 0; j < tf.workersCount; j++ {
			workersGroup.Go(wrapStage(ectx, tf.jobChs[i], tf.jobChs[i+1], stage))
		}
	}

	for i := 0; i < tf.workersCount; i++ {
		workersGroup.Go(tf.producer(ectx, tf.jobChs[len(stages)]))
	}

	if err := workersGroup.Wait(); err != nil {
		return err
	}

	return nil
}

func (tf *TxFilter) HandleTxs(ctx context.Context, txs []*model.Tx) error {
	for i := range txs {
		tf.jobChs[0] <- &Job{
			acceptedTime: time.Now(),
			Tx:           txs[i],
			Accs:         make(map[string]map[solana.PublicKey]osolana.Unpacker),
			TokenAccsInfo: &model.TokenAccsInfo{
				Owners: make(map[solana.PublicKey]solana.PublicKey),
				Mints:  make(map[solana.PublicKey]solana.PublicKey),
			},
			Skip: map[string]struct{}{},
		}
	}

	return nil
}

func (tf *TxFilter) producer(ctx context.Context, recvCh <-chan *Job) func() error {
	return func() error {
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case job, ok := <-recvCh:
				if !ok {
					return nil
				}
				if job == nil {
					continue
				}
				if job.Err != nil {
					tf.logger.Error("tx handle error", "txHash", job.Tx.Transaction.Signatures[0].String(), "err", job.Err.Error())
					continue
				}

				if txs, ok := job.Res.([]any); ok {
					StageMetricsInstance.TxProcessingDuration.WithLabelValues("produce").Observe(time.Since(job.acceptedTime).Seconds())
					if err := tf.db.ProduceSolanaResults(ctx, txs); err != nil {
						tf.logger.Error("could not handle produce transactions", "err", err)
						// return err
					}
				} else {
					tf.logger.Warn("unexpected result variant", "result", job.Res)
				}
			}
		}
	}
}

// WKmDqXcBHdpEYK7RMWzBWrpbZLbgEqz5UtTKzBMkoi5Lc2dnerehfPXU7rGXdNf4pV9eMgiy9NFqRkVBkHVPY8a
// 3pMoYrHdwYaPpGNJ8ZY3QVYzz6u5AzxuagWib2ga8MvH4iarFmjAPTFCU1NXePqPxM2njspAostaUhBXDEaDnfv
