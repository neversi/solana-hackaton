package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	client           *redis.Client
	cfg              *config.Redis
	logger           scratchLogger.Logger
	lowExecutionTime time.Duration
}

// NewStore creates a new Redis store
func NewStore(ctx context.Context, cfg *config.Redis, logger scratchLogger.Logger) (*Store, error) {
	client := redis.NewClient(&redis.Options{
		Addr:        fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:    cfg.Password,
		DB:          cfg.DB,
		PoolSize:    cfg.PoolSize,
		ReadTimeout: -1,
	})

	// Проверяем подключение
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Store{
		client:           client,
		cfg:              cfg,
		logger:           logger,
		lowExecutionTime: cfg.LowExecutionTime,
	}, nil
}

// Close closes the Redis connection
func (s *Store) Close() error {
	return s.client.Close()
}
