package databus

import (
	"context"

	"github.com/neversi/solana-hackaton/taskproducer/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Databus interface {
	ProduceOne(ctx context.Context, topic string, message []byte) error
	Consume(ctx context.Context, consumerGroupID string, topic string, messageHandler databus.ConsumerMessageHandler) error
	ProduceMany(ctx context.Context, topic string, messages [][]byte) error
	Close() error
}

type Client struct {
	d                 Databus
	logger            scratchLogger.Logger
	TaskResponseTopic string
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka) (*Client, error) {
	d, err := databus.New(databus.Config{
		Brokers:           cfg.Brokers,
		Login:             cfg.Login,
		Password:          cfg.Password,
		SASLMechanism:     databus.SASLType(cfg.SaslMechanism),
		MaxProcessingTime: cfg.MaxProcessingTime,
		Offset:            databus.OffsetNewest,
		ClientID:          cfg.ClientId,
	}, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		d:                 d,
		logger:            logger,
		TaskResponseTopic: cfg.TaskResponseTopic,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
