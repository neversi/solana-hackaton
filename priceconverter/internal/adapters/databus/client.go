package databus

import (
	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Client struct {
	logger scratchLogger.Logger

	d                *databus.Databus
	solanaPriceTopic string
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka) (*Client, error) {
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

		d:                d,
		solanaPriceTopic: cfg.SolanaPoolsTopic,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
