package metric

import (
	"context"

	gnats "github.com/nats-io/nats.go"
)

type subscriber struct {
	*gnats.Conn
}

type Subscriber interface {
	SubscribeWithContext(ctx context.Context, subject string, handler gnats.MsgHandler) (*gnats.Subscription, error)
}

func WrapSubscriber(conn *gnats.Conn) Subscriber {
	return &subscriber{
		Conn: conn,
	}
}

func (s *subscriber) SubscribeWithContext(ctx context.Context, subject string, handler gnats.MsgHandler) (*gnats.Subscription, error) {
	sub, err := s.Subscribe(subject, func(msg *gnats.Msg) {
		AddNatsMessagesReceivedCount(ctx, subject, 1)
		handler(msg)
	})

	return sub, err
}
