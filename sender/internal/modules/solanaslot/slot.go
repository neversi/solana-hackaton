package solanaslot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/metrics"
	"github.com/redis/go-redis/v9"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

var ErrLockLocked = errors.New("lock is already held, try again")

type Databus interface {
	ProduceSlot(ctx context.Context, slot uint64, topic string) error
	ProduceSlots(ctx context.Context, slots []uint64, topic string) error
}

// SlotHandler handles new slots coming from solana blockchain
type SlotHandler struct {
	logger *slog.Logger

	redisCli *redis.Client

	databus Databus

	leader    *Leader
	commitKey string

	processing sync.Mutex
	canSend    bool
	lastSlot   uint64

	commitmentLevel config.SolanaCommitmentType
	solCli          *osolana.SolanaClient

	lastErr chan error
}

// NewSlotHandler constructor
func NewSlotHandler(
	logger logger.Logger,
	cli *redis.Client,
	solCli *osolana.SolanaClient,
	db Databus,
	cfg config.SolanaSlot,
) (*SlotHandler, error) {
	sl := SlotHandler{
		logger:    logger.GetSlogLogger().With("service", "solana-slot-listener"),
		commitKey: cfg.CommitedSlotKey,
		redisCli:  cli,
		databus:   db,
		lastErr:   make(chan error, 1),
		lastSlot:  cfg.StartFrom,
	}

	if sl.lastSlot == 0 {
		lastSlot, err := sl.readSlot(context.Background())
		if err != nil {
			return nil, fmt.Errorf("could not read slot: %w", err)
		}
		if lastSlot == 0 {
			lastSlot = math.MaxUint64
		}
		sl.lastSlot = lastSlot
	}

	slotOnPromote := func() {
		sl.processing.Lock()
		defer sl.processing.Unlock()

		lastSlot, err := sl.readSlot(context.Background())
		if err != nil {
			sl.lastErr <- err
			return
		}

		metrics.SolanaSlotMetrics.LeaderReelectCounter.WithLabelValues().Inc()

		if lastSlot == 0 {
			lastSlot = math.MaxUint64
		}
		sl.lastSlot = lastSlot
		sl.canSend = true
	}

	slotOnDemote := func() {
		sl.processing.Lock()
		defer sl.processing.Unlock()

		sl.lastSlot = math.MaxUint64
		sl.canSend = false
	}

	slotOnError := func(err error) {
		sl.processing.Lock()
		defer sl.processing.Unlock()

		sl.lastSlot = math.MaxUint64
		sl.canSend = false
		sl.lastErr <- err
	}

	sl.leader = NewLeaderElection(logger, cli, cfg.LeaderKey, slotOnPromote, slotOnDemote, slotOnError)

	return &sl, nil
}

const confirmedTopicPostfix = "-confirmed"
const finalizedTopicPostfix = "-finalized"

// Handler handles the new slot
func (sl *SlotHandler) Handler(ctx context.Context, slot uint64) error {
	select {
	case leaderErr := <-sl.lastErr:
		return leaderErr
	default:
	}

	sl.processing.Lock()
	defer sl.processing.Unlock()

	if !sl.canSend {
		return nil
	}

	// TODO make a separate goroutine which will send old range slot
	// 1 minute (60000ms/400ms=150 slots) real time tolerance
	if sl.lastSlot != math.MaxUint64 && slot-sl.lastSlot < 150 {
		go func(lastSlot uint64) {
			slotsFinalized := make([]uint64, 0, 50)
			slotsConfirmed := make([]uint64, 0, 50)
			for ; lastSlot < slot; lastSlot++ {
				slotsFinalized = append(slotsFinalized, lastSlot-40)
				slotsConfirmed = append(slotsConfirmed, lastSlot)
				if !(len(slotsConfirmed) >= 50 || lastSlot == slot-1) {
					continue
				}
				select {
				case <-ctx.Done():
					sl.logger.Info("producing stopped")
					sl.logger.Error(ctx.Err().Error())
					return
				default:
				}
				if err := sl.databus.ProduceSlots(ctx, slotsConfirmed, confirmedTopicPostfix); err != nil {
					sl.logger.Error("could not produce slot", "error", err)
					return
				}

				if err := sl.databus.ProduceSlots(ctx, slotsFinalized, finalizedTopicPostfix); err != nil {
					sl.logger.Error("could not produce slot", "error", err)
					return
				}
				slotsConfirmed = slotsConfirmed[:0]
				slotsFinalized = slotsFinalized[:0]
			}
		}(sl.lastSlot)
		sl.lastSlot = math.MaxUint64
	}

	if err := sl.databus.ProduceSlot(ctx, slot, confirmedTopicPostfix); err != nil {
		return fmt.Errorf("could not produce slot: %w", err)
	}

	if err := sl.databus.ProduceSlot(ctx, slot-40, finalizedTopicPostfix); err != nil {
		return fmt.Errorf("could not produce slot: %w", err)
	}

	if err := sl.commitSlot(context.Background(), slot); err != nil {
		return fmt.Errorf("could not commit slot: %w", err)
	}

	return nil
}

func (sl *SlotHandler) SetLastSlot(slot uint64) {
	sl.processing.Lock()
	defer sl.processing.Unlock()
	if !sl.canSend {
		return
	}

	sl.lastSlot = slot
}

const lockTTL = 5 * time.Second
const retriesCount = 5

func (sl *SlotHandler) commitSlot(ctx context.Context, slot uint64) error {
	lockKey := "lock:" + sl.commitKey
	lockValue := "commit"
	retriesCount := 0
retry:
	acquired, err := sl.redisCli.SetNX(ctx, lockKey, lockValue, lockTTL).Result()
	if err != nil {
		return fmt.Errorf("could not acquire lock: %w", err)
	}

	if !acquired {
		sl.logger.Info("lock is already held")
		retriesCount++
		if retriesCount > 5 {
			return ErrLockLocked
		}
		time.Sleep(500 * time.Millisecond)
		goto retry
	}

	defer sl.releaseLock(lockKey, lockValue)

	err = sl.redisCli.Set(ctx, sl.commitKey, slot, 0).Err()
	if err != nil {
		return fmt.Errorf("could not write value: %w", err)
	}

	sl.logger.Info("slot commited", "slot", slot)

	return nil
}

func (sl *SlotHandler) readSlot(ctx context.Context) (uint64, error) {
	lockKey := "lock:" + sl.commitKey
	lockValue := "read"

	acquired, err := sl.redisCli.SetNX(ctx, lockKey, lockValue, lockTTL).Result()
	if err != nil {
		return 0, fmt.Errorf("error acquiring lock: %w", err)
	}
	if !acquired {
		sl.logger.Info("lock is already held")
		return 0, ErrLockLocked
	}

	defer sl.releaseLock(lockKey, lockValue) // Ensure lock is released

	// Perform the read operation
	res := sl.redisCli.Get(ctx, sl.commitKey)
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

func (sl *SlotHandler) releaseLock(lockKey, expectedValue string) {
	val, err := sl.redisCli.Get(context.Background(), lockKey).Result()
	if err == redis.Nil {
		return // Lock does not exist
	} else if err != nil {
		sl.logger.Error("check lock while release", "err", err)
		return
	}

	// Ensure only the owner can release the lock
	if val == expectedValue {
		sl.redisCli.Del(context.Background(), lockKey)
		sl.logger.Debug("lock released")
	}
}

// Close closer
func (sl *SlotHandler) Close(_ context.Context) error {
	sl.processing.Lock()
	defer sl.processing.Unlock()
	sl.canSend = false

	if err := sl.leader.Stop(); err != nil {
		return fmt.Errorf("error stopping leader election: %w", err)
	}

	return nil
}
