package metric

import (
	"context"

	gnats "github.com/nats-io/nats.go"
)

type publisher struct {
	*gnats.Conn
}

type Publisher interface {
	PublishWithContext(ctx context.Context, subject string, data []byte) error
}

func WrapPublisher(conn *gnats.Conn) Publisher {
	return &publisher{
		Conn: conn,
	}
}

func (p *publisher) PublishWithContext(ctx context.Context, subject string, data []byte) error {
	if err := p.Publish(subject, data); err != nil {
		AddNatsMessagesSendErrors(ctx, subject, 1)
		return err
	}

	AddNatsMessagesSentCount(ctx, subject, 1)
	return nil
}
