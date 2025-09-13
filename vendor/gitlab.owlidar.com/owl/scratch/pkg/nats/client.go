// Package nats is an adapter to work with nats
package nats

import (
	"context"

	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"gitlab.owlidar.com/owl/scratch/pkg/nats/metric"

	gnats "github.com/nats-io/nats.go"
)

type Config struct {
	ConnectionString string
}

// Nats is a structure of nats client
type Nats struct {
	conn       *gnats.Conn
	publisher  metric.Publisher
	subscriber metric.Subscriber
	logger     scratchLogger.Logger
}

type Databus interface {
	Publish(ctx context.Context, subject string, data []byte) error
	Subscribe(ctx context.Context, subject string, handler gnats.MsgHandler) (*gnats.Subscription, error)
}

type Option func(cfg *Config)

// New creates a new nats client
func New(cfg Config, logger scratchLogger.Logger, opts ...Option) (Databus, error) {
	for _, opt := range opts {
		opt(&cfg)
	}

	conn, err := gnats.Connect(cfg.ConnectionString)
	if err != nil {
		return nil, err
	}

	p := &Nats{
		conn:       conn,
		logger:     logger,
		publisher:  metric.WrapPublisher(conn),
		subscriber: metric.WrapSubscriber(conn),
	}

	return p, nil
}

// Publish method writes the data to the subject.
func (n *Nats) Publish(ctx context.Context, subject string, data []byte) error {
	return n.publisher.PublishWithContext(ctx, subject, data)
}

// Subscribe method listens to a subject and processes messages with the provided handler.
func (n *Nats) Subscribe(ctx context.Context, subject string, handler gnats.MsgHandler) (*gnats.Subscription, error) {
	return n.subscriber.SubscribeWithContext(ctx, subject, handler)
}

// Close closes nats connection
func (n *Nats) Close() {
	n.conn.Close()
}
