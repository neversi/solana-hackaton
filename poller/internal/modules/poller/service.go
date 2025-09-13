package poller

import (
	"context"

	"github.com/neversi/solana-hackaton/poller/internal/config"
	"github.com/neversi/solana-hackaton/poller/internal/models"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Listener interface {
	ListenToAccountTokenTransfers(accountAddress string, tokenMint ...string) (<-chan *models.TokenTransferEvent, error)
	SetTxUntil(account string, signature models.Signature)
	GetTxUntil(account string) models.Signature
	Close(ctx context.Context) error
}

type SignatureStorage interface {
	StoreLastProcessedSignature(ctx context.Context, account string, signature models.Signature) error
	GetLastProcessedSignature(ctx context.Context, account string) (models.Signature, error)
}

// produce event to databus (deposited_trader, deposited_lender)
type Databus interface {
	ProduceEvent(ctx context.Context, sender string, amount uint64, decimals uint32) error
}

type Poller struct {
	logger   logger.Logger
	db       Databus
	listener Listener
	storage  SignatureStorage
}

func NewAccountPoller(logger logger.Logger, db Databus, listener Listener, storage SignatureStorage, cfg *config.Config) *Poller {
	return &Poller{
		logger:   logger,
		db:       db,
		listener: listener,
		storage:  storage,
	}
}

func toNumber(amount uint64, decimals uint8) float64 {
	divisor := uint64(1)
	for i := uint8(0); i < decimals; i++ {
		divisor *= 10
	}
	return float64(amount) / float64(divisor)
}

func (p *Poller) Start(ctx context.Context, account string, tokenMints string) error {
	lastSignature, err := p.storage.GetLastProcessedSignature(ctx, account)
	if err != nil {
		p.logger.Error(ctx, "failed to get last processed signature", "error", err, "account", account)
		return err
	}
	p.logger.Info(ctx, "last processed signature", "account", account, "signature", lastSignature)
	p.listener.SetTxUntil(account, lastSignature)

	eventsCh, err := p.listener.ListenToAccountTokenTransfers(account, tokenMints)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				p.logger.Info(ctx, "stopping account poller", "account", account)
				return
			case event, ok := <-eventsCh:
				if !ok {
					p.logger.Info(ctx, "events channel closed", "account", account)
					return
				}

				if err := p.db.ProduceEvent(context.Background(), event.From, event.Amount, uint32(event.Decimals)); err != nil {
					p.logger.Error(ctx, "failed to produce event", "error", err)
					// add DLQ to resend the event
					continue
				}

				p.logger.Info(ctx, "produced event", "from", event.From, "to", event.To, "amount", toNumber(event.Amount, event.Decimals), "mint", event.TokenMint, "signature", event.Signature, "slot", event.Slot)

				if event.Slot >= p.listener.GetTxUntil(account).Slot {
					p.logger.Info(ctx, "new signature is newer", "account", account, "signature", event.Signature)

					if err := p.storage.StoreLastProcessedSignature(context.Background(), account, models.Signature{Sig: event.Signature, Slot: event.Slot}); err != nil {
						p.logger.Error(ctx, "failed to store last processed signature", "err", err, "account", account, "signature", event.Signature)
					}
					p.logger.Info(ctx, "stored last processed signature", "account", account, "signature", event.Signature)

					p.listener.SetTxUntil(account, models.Signature{
						Sig:  event.Signature,
						Slot: event.Slot,
					})

				}
			}
		}
	}()

	return nil
}
