package oteladapter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/IBM/sarama"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

// ConsumerGroupHandler обертка, т.к. тут нам надо использовать переопределенный ConsumerGroupClaim.
// Который добавляет контекст с трейсингом в сообщения
type ConsumerGroupHandler interface {
	// Setup is run at the beginning of a new session, before ConsumeClaim.
	Setup(session sarama.ConsumerGroupSession) error

	// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
	// but before the offsets are committed for the very last time.
	Cleanup(session sarama.ConsumerGroupSession) error

	// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
	// Once the Messages() channel is closed, the Handler must finish its processing
	// loop and exit.
	ConsumeClaim(session sarama.ConsumerGroupSession, claim ConsumerGroupClaim) error
}

// ConsumerGroupClaim переопределение sarama.ConsumerGroupClaim
type ConsumerGroupClaim interface {
	sarama.ConsumerGroupClaim

	// MessagesWithContext канал сообщений из  claim-а с контекстом(для трейсинга).
	MessagesWithContext() <-chan *ConsumerMessageWithContext
}

// ConsumerMessageWithContext обертка для sarama.ConsumerMessage с контекстом для трейсинга
type ConsumerMessageWithContext struct {
	Ctx context.Context
	Msg *sarama.ConsumerMessage
}

type consumerGroupClaim struct {
	sarama.ConsumerGroupClaim
	messagesWithContext chan *ConsumerMessageWithContext
}

// MessagesWithContext канал сообщений с контекстом
func (c consumerGroupClaim) MessagesWithContext() <-chan *ConsumerMessageWithContext {
	return c.messagesWithContext
}

// WrapConsumerGroupHandler обертка sarama.ConsumerGroupHandler, которая будет трейсить
func WrapConsumerGroupHandler(handler ConsumerGroupHandler, saramaConfig *sarama.Config, opts ...Option) sarama.ConsumerGroupHandler {
	cfg := newConfig(opts...)

	return &consumerGroupHandler{
		ConsumerGroupHandler: handler,
		saramaConfig:         saramaConfig,
		cfg:                  cfg,
	}
}

type consumerGroupHandler struct {
	ConsumerGroupHandler
	saramaConfig *sarama.Config
	cfg          config
}

func (c consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	cgClaim := consumerGroupClaim{
		ConsumerGroupClaim:  claim,
		messagesWithContext: make(chan *ConsumerMessageWithContext, c.saramaConfig.ChannelBufferSize),
	}

	go func() {
		defer close(cgClaim.messagesWithContext)

		sessionCtx := session.Context()
		for {
			select {
			case msgWithoutCtx, ok := <-cgClaim.ConsumerGroupClaim.Messages():
				if !ok {
					return
				}
				// Время получения сообщения до обработки
				timeRecieved := time.Now()
				// Создаем span.
				attrs := []attribute.KeyValue{
					semconv.MessagingSystem("kafka"),
					semconv.MessagingDestinationKindTopic,
					semconv.MessagingDestinationName(msgWithoutCtx.Topic),
					semconv.MessagingOperationReceive,
					semconv.MessagingMessageID(strconv.FormatInt(msgWithoutCtx.Offset, 10)),
					semconv.MessagingKafkaSourcePartition(int(msgWithoutCtx.Partition)),
				}
				opts := []trace.SpanStartOption{
					trace.WithAttributes(attrs...),
					trace.WithSpanKind(trace.SpanKindConsumer),
				}
				newCtx, span := c.cfg.Tracer.Start(context.Background(), fmt.Sprintf("%s receive", msgWithoutCtx.Topic), opts...)

				cgClaim.messagesWithContext <- &ConsumerMessageWithContext{
					Ctx: newCtx,
					Msg: msgWithoutCtx,
				}
				span.End()
				// записываем в метрику время когда закинули сообщение
				ConsumeMessageDurationRecord(newCtx, c.saramaConfig.ClientID, msgWithoutCtx.Topic, time.Since(timeRecieved).Seconds())

			case <-sessionCtx.Done():
				return
			}
		}
	}()

	return c.ConsumerGroupHandler.ConsumeClaim(session, cgClaim)
}
