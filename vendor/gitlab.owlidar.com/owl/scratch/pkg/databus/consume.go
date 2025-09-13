package databus

import (
	"context"
	"errors"
	"log/slog"
	"unsafe"

	"github.com/IBM/sarama"
	oteladapter "gitlab.owlidar.com/owl/scratch/pkg/databus/otel_adapter"
	"go.opentelemetry.io/otel"
)

type ConsumerMessageHandler = func(ctx context.Context, payload TopicMessage) error

func (d *Databus) Consume(
	ctx context.Context,
	consumerGroupId string,
	topic string,
	messageHandler ConsumerMessageHandler,
) error {
	cg, err := sarama.NewConsumerGroupFromClient(consumerGroupId, d.client)
	if err != nil {
		return err
	}
	defer func() {
		errClose := cg.Close()
		if errClose != nil {
			slog.Warn(
				"[Databus] error by close consumer group",
				"error", errClose,
			)
		}
	}()

	// В конфигах у нас включен лог ошибок от консюмера. Сами ошибки попадают в отдельный канал, который необходимо читать
	go func() {
		for err := range cg.Errors() {
			slog.Warn(
				"[Databus] error processing consumer message",
				"error", err.Error(),
			)
		}
	}()

	// Оборачиваем хэндлер в свой для трейсинга и метрик
	otelHandler := oteladapter.WrapConsumerGroupHandler(
		&saramaConsumeHandler{
			messageHandler:  messageHandler,
			consumerGroupID: consumerGroupId,
		},
		d.saramaConfig,
		oteladapter.WithTracerProvider(otel.GetTracerProvider()),
	)

	for {
		// `Consume` следует вызывать внутри бесконечного цикла, т.к. когда
		// происходит ребалансировка на стороне сервера происходит отключение сессий.
		//
		// В Consume происходит создание session и claim-ма для каждой партиции.
		errConsume := cg.Consume(
			ctx,
			[]string{topic},
			otelHandler,
		)
		if errConsume != nil {
			return errConsume
		}
	}
}

type saramaConsumeHandler struct {
	messageHandler  ConsumerMessageHandler
	consumerGroupID string
}

func (h *saramaConsumeHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *saramaConsumeHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *saramaConsumeHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim oteladapter.ConsumerGroupClaim) error {
	slog.Info(
		"[Databus] consumer started",
		"topic", claim.Topic(),
		"memberId", session.MemberID(),
	)

	ctx := session.Context()
	for {
		select {
		case message, ok := <-claim.MessagesWithContext():
			if !ok {
				return errors.New("[Databus] message channel was closed")
			}

			oteladapter.ConsumeSizeMessageAdd(ctx, message.Msg.Topic, h.consumerGroupID, float64(unsafe.Sizeof(message)))
			if err := h.messageHandler(message.Ctx, TopicMessage{
				Msg:       message.Msg.Value,
				Timestamp: message.Msg.Timestamp,
				Topic:     message.Msg.Topic,
				Offset:    message.Msg.Offset,
				Partition: message.Msg.Partition,
			}); err != nil {
				slog.Error(
					"[Databus] error processing consumer message",
					"error", err.Error(),
					"topic", message.Msg.Topic,
					"message", message.Msg.Value,
					"partition", message.Msg.Partition,
					"offset", message.Msg.Offset,
				)
				oteladapter.ConsumeErrorMessageCountAdd(ctx, message.Msg.Topic, h.consumerGroupID, 1)

				return err
			}

			session.MarkMessage(message.Msg, "")
			oteladapter.ConsumeDoneMessageCountAdd(ctx, message.Msg.Topic, h.consumerGroupID, 1)
		case <-ctx.Done():
			return nil
		}
	}
}
