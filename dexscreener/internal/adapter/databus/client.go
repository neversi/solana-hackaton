package databus

import (
	"context"

	"github.com/neversi/solana-hackaton/dexscreener/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Databus interface {
	ProduceOne(ctx context.Context, topic string, message []byte) error
	Consume(ctx context.Context, consumerGroupID string, topic string, messageHandler databus.ConsumerMessageHandler) error
	Close() error
}

type Client struct {
	d                     Databus
	logger                scratchLogger.Logger
	consumerCount         int
	workerCount           int
	taskRequestTopic      string
	taskResultTopic       string
	taskStatusUpdateTopic string
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka) (*Client, error) {
	d, err := databus.New(databus.Config{
		Brokers:           cfg.Brokers,
		Login:             cfg.Login,
		Password:          cfg.Password,
		SASLMechanism:     databus.SASLType(cfg.SaslMechanism),
		MaxProcessingTime: cfg.MaxProcessingTime,
		Offset:            databus.Offset(databus.OffsetNewest),
		ClientID:          cfg.ClientId,
	}, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		d:                     d,
		logger:                logger,
		consumerCount:         cfg.ConsumerCount,
		workerCount:           cfg.ConsumerWorkerCount,
		taskRequestTopic:      cfg.TaskRequestTopic,
		taskResultTopic:       cfg.TaskResultTopic,
		taskStatusUpdateTopic: cfg.TaskStatusUpdateTopic,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
