package databus

import (
	"context"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Databus interface {
	ProduceOne(ctx context.Context, topic string, message []byte) error
	ProduceMany(ctx context.Context, topic string, messages [][]byte) error
	Consume(ctx context.Context, consumerGroupID string, topic string, messageHandler databus.ConsumerMessageHandler) error
	Close() error
}

type Client struct {
	d                        Databus
	ethereumTransactionTopic string
	baseTransactionTopic     string
	bscTransactionTopic      string
	solanaTransactionTopic   string
	solanaSlotTopic          string
	symbol                   blockchain.BlockchainSymbol
}

func NewClient(logger scratchLogger.Logger, cfg *config.Kafka, symbol blockchain.BlockchainSymbol) (*Client, error) {
	d, err := databus.New(databus.Config{
		Brokers:       cfg.Brokers,
		Login:         cfg.Login,
		Password:      cfg.Password,
		SASLMechanism: databus.SASLType(cfg.SASLMechanism),
		Offset:        databus.Offset(cfg.InitialConsumerOffset),
		ClientID:      cfg.ClientID,
	}, logger)
	if err != nil {
		return nil, err
	}

	return &Client{
		d:                        d,
		ethereumTransactionTopic: cfg.EthereumTransactionTopic,
		baseTransactionTopic:     cfg.BaseTransactionTopic,
		bscTransactionTopic:      cfg.BSCTransactionTopic,
		solanaTransactionTopic:   cfg.SolanaTransactionTopic,
		solanaSlotTopic:          cfg.SolanaSlotTopic,
		symbol:                   symbol,
	}, nil
}

func (c *Client) Close() error {
	return c.d.Close()
}
