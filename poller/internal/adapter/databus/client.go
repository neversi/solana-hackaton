package databus

import (
	"github.com/neversi/solana-hackaton/poller/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Client struct {
	logger scratchLogger.Logger

	d          *databus.Databus
	eventTopic string
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka, topic string) (*Client, error) {
	d, err := databus.New(databus.Config{
		ClientID:          cfg.ClientId,
		Brokers:           cfg.Brokers,
		Login:             cfg.Login,
		Password:          cfg.Password,
		Offset:            databus.OffsetOldest,
		SASLMechanism:     databus.SASLType(cfg.SaslMechanism),
		MaxProcessingTime: cfg.MaxProcessingTime,
	}, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		logger: logger,

		d:          d,
		eventTopic: cfg.EventTopic,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
