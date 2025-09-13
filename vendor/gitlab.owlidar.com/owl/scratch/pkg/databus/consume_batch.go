package databus

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"unsafe"

	"github.com/IBM/sarama"
	oteladapter "gitlab.owlidar.com/owl/scratch/pkg/databus/otel_adapter"
	"go.opentelemetry.io/otel"
)

type ConsumerMessageHandlerBatch = func(ctx context.Context, payload []TopicMessage) error

const (
	batchSizeDefault  = 1
	bathTimeoutDefult = time.Minute
)

func (d *Databus) ConsumeBatch(
	ctx context.Context,
	consumerGroupId string,
	topic string,
	batchSize int,
	batchTimeout time.Duration,
	messageHandler ConsumerMessageHandlerBatch,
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
	otelHandler := oteladapter.WrapConsumerGroupHandler(&saramaConsumeHandlerBatch{
		messageHandler:  messageHandler,
		batchSize:       batchSize,
		batchTimeout:    batchTimeout,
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

type saramaConsumeHandlerBatch struct {
	messageHandler  ConsumerMessageHandlerBatch
	batchSize       int
	batchTimeout    time.Duration
	consumerGroupID string
}

func (h *saramaConsumeHandlerBatch) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *saramaConsumeHandlerBatch) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *saramaConsumeHandlerBatch) ConsumeClaim(session sarama.ConsumerGroupSession, claim oteladapter.ConsumerGroupClaim) error {
	slog.Info(
		"[Databus] consumer started",
		"topic", claim.Topic(),
		"memberId", session.MemberID(),
	)
	if h.batchSize <= 0 {
		h.batchSize = batchSizeDefault
	}

	if h.batchTimeout <= 0 {
		h.batchTimeout = bathTimeoutDefult
	}

	var (
		batchMsg    = make([]TopicMessage, 0, h.batchSize)
		lastMsg     *oteladapter.ConsumerMessageWithContext
		tmeoutBatch = time.NewTicker(h.batchTimeout)
	)

	ctx := session.Context()
	for {
		select {
		case message, ok := <-claim.MessagesWithContext():
			if !ok {
				return errors.New("[Databus] message channel was closed")
			}
			oteladapter.ConsumeSizeMessageAdd(ctx, message.Msg.Topic, h.consumerGroupID, float64(unsafe.Sizeof(message)))

			// добавляем сообщение в батч и сохраняем его.
			batchMsg = append(batchMsg, TopicMessage{
				Msg:       message.Msg.Value,
				Timestamp: message.Msg.Timestamp,
				Partition: message.Msg.Partition,
				Offset:    message.Msg.Offset,
				Topic:     message.Msg.Topic,
			})
			lastMsg = message

			// Если размер батча недостаточный - выходим из select-а
			if len(batchMsg) < h.batchSize {
				break
			}

			if err := h.messageHandler(message.Ctx, batchMsg); err != nil {
				slog.Error(
					"[Databus] error processing consumer message batch",
					"error", err.Error(),
					"topic", lastMsg.Msg.Topic,
					"partition", lastMsg.Msg.Partition,
					"offset", lastMsg.Msg.Offset,
				)
				oteladapter.ConsumeErrorMessageCountAdd(ctx, lastMsg.Msg.Topic, h.consumerGroupID, len(batchMsg))
				return err
			}

			session.MarkMessage(lastMsg.Msg, "")
			oteladapter.ConsumeDoneMessageCountAdd(ctx, lastMsg.Msg.Topic, h.consumerGroupID, len(batchMsg))

			batchMsg = batchMsg[:0]
			// перезапускаем отчет, т.к. обработали батч
			tmeoutBatch.Reset(h.batchTimeout)
		case <-tmeoutBatch.C:
			if len(batchMsg) <= 0 {
				break
			}

			if err := h.messageHandler(lastMsg.Ctx, batchMsg); err != nil {
				slog.Error(
					"[Databus] error processing consumer message batch",
					"error", err.Error(),
					"topic", lastMsg.Msg.Topic,
					"partition", lastMsg.Msg.Partition,
					"offset", lastMsg.Msg.Offset,
				)
				oteladapter.ConsumeErrorMessageCountAdd(ctx, lastMsg.Msg.Topic, h.consumerGroupID, len(batchMsg))
				return err
			}

			session.MarkMessage(lastMsg.Msg, "")
			oteladapter.ConsumeDoneMessageCountAdd(ctx, lastMsg.Msg.Topic, h.consumerGroupID, len(batchMsg))
			batchMsg = batchMsg[:0]
		case <-ctx.Done():
			return nil
		}
	}
}
