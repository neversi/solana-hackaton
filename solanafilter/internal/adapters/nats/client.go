package nats

import (
	"context"
	"strings"

	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/userfilter/pkg/models"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	scratchNats "gitlab.owlidar.com/owl/scratch/pkg/nats"
)

type Listener interface {
	ConsumeFilters(ctx context.Context, onNewFilter func(models.FilterPresent)) error
}

type Client struct {
	logger scratchLogger.Logger

	cfg config.Nats

	cli scratchNats.Databus
}

// New creates a new nats client
func New(logger scratchLogger.Logger, cfg *config.Nats) (*Client, error) {
	scratchConfig := scratchNats.Config{
		ConnectionString: connectionString(cfg),
	}

	client, err := scratchNats.New(scratchConfig, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		logger: logger,
		cli:    client,
		cfg:    *cfg,
	}, nil
}

// connectionString creates a string to connect to nats
func connectionString(cfg *config.Nats) string {
	const baseURL = "nats://"
	const colonSep = ":"
	const sep = "@"

	var builder strings.Builder

	if cfg.User == "" && cfg.Password == "" {
		builder.Grow(len(baseURL) + len(cfg.Host))
		builder.WriteString(baseURL)
		builder.WriteString(cfg.Host)

		return builder.String()
	}

	builder.Grow(len(baseURL) +
		len(cfg.User) +
		len(colonSep) +
		len(cfg.Password) +
		len(sep) +
		len(cfg.Host))

	builder.WriteString(baseURL)
	builder.WriteString(cfg.User)
	builder.WriteString(colonSep)
	builder.WriteString(cfg.Password)
	builder.WriteString(sep)
	builder.WriteString(cfg.Host)

	return builder.String()
}
