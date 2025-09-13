package databus

import (
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Client struct {
	logger scratchLogger.Logger

	d                      *databus.Databus
	solanaTransactionTopic string
	solanaResultTopic      string
	solanaSwapTopic        string
	solanaTxBatchSize      int
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka, topic string) (*Client, error) {
	d, err := databus.New(databus.Config{
		Brokers:           cfg.Brokers,
		Login:             cfg.Login,
		Password:          cfg.Password,
		SASLMechanism:     databus.SASLType(cfg.SASLMechanism),
		Offset:            databus.Offset(cfg.InitialConsumerOffset),
		ClientID:          cfg.ClientID,
		MaxProcessingTime: cfg.MaxProcessingTime,
	}, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		logger: logger,

		d:                      d,
		solanaTransactionTopic: cfg.SolanaTransactionTopic,
		solanaResultTopic:      topic,
		solanaTxBatchSize:      cfg.SolanaTransactionBatchSize,
		solanaSwapTopic:        cfg.SolanaSwapTopic,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
