package oteladapter

import (
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"

	"github.com/IBM/sarama"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

// SyncProducer ...
type SyncProducer interface {
	sarama.SyncProducer

	SendMessageWithContext(ctx context.Context, topic string, msg []byte) (partition int32, offset int64, err error)
	SendMessagesWithContext(ctx context.Context, topic string, msgs [][]byte) error
}

type syncProducer struct {
	sarama.SyncProducer
	cfg          config
	saramaConfig *sarama.Config
}

// SendMessageWithContext вызываем отправку сообщения от producer-а, добавив span и метрики
func (p *syncProducer) SendMessageWithContext(ctx context.Context, topic string, msg []byte) (partition int32, offset int64, err error) {
	saramaMessage := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(msg),
	}
	// время когда начинаем обрабатывать сообщение и отправлять его
	timeMessage := time.Now()

	// создаем span для трейсинга
	span := startProducerSpan(ctx, p.cfg, p.saramaConfig.Version, saramaMessage)
	// Отправляем сообщение
	partition, offset, err = p.SyncProducer.SendMessage(saramaMessage)
	// останавливаем спан, добавляя информацию куда отправили и статус
	finishProducerSpan(span, partition, offset, err)
	if err != nil {
		// В случае ошибки, увеличиваем счетчик не успешно отправленных сообщений
		ProduceErrorMessageCountAdd(ctx, p.saramaConfig.ClientID, topic, 1)
		return partition, offset, err
	}

	// при успехе, записываем задержку отправки сообщения в секундах
	ProduceLatencyRecord(ctx, p.saramaConfig.ClientID, topic, time.Since(timeMessage).Seconds())
	// увеличиваем счетчик успешно отправленных сообщений
	ProduceSuccessMessageCountAdd(ctx, p.saramaConfig.ClientID, topic, 1)
	return partition, offset, nil
}

// SendMessagesWithContext вызываем отправку сообщения от producer-а, обернув в span и добавив метрики
func (p *syncProducer) SendMessagesWithContext(ctx context.Context, topic string, msgs [][]byte) error {
	// Хотя вызывается один SendMessages, каждое сообщение оборачиваем в спан
	spans := make([]trace.Span, len(msgs))
	saramaMessages := make([]*sarama.ProducerMessage, len(msgs))
	for i, msg := range msgs {
		saramaMessages[i] = &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.ByteEncoder(msg),
		}
		spans[i] = startProducerSpan(ctx, p.cfg, p.saramaConfig.Version, saramaMessages[i])
	}
	timeStartSend := time.Now()

	// отправляем сообщение
	err := p.SyncProducer.SendMessages(saramaMessages)
	if err != nil {
		// закрываем спаны
		for i := range spans {
			finishProducerSpan(spans[i], saramaMessages[i].Partition, saramaMessages[i].Offset, err)
		}
		// увеличиваем количесвто неотправленных сообщений
		ProduceErrorMessageCountAdd(ctx, p.saramaConfig.ClientID, topic, int64(len(saramaMessages)))
	} else {
		for i := range spans {
			// закрываем спаны
			finishProducerSpan(spans[i], saramaMessages[i].Partition, saramaMessages[i].Offset, err)
			// Время отправки сообщения в секундах.
			ProduceLatencyRecord(ctx, p.saramaConfig.ClientID, topic, time.Since(timeStartSend).Seconds())
			// увеличиваем счетчик успешно отправленных сообщений
			ProduceSuccessMessageCountAdd(ctx, p.saramaConfig.ClientID, topic, 1)
		}
	}

	return err
}

// WrapSyncProducer wraps a sarama.SyncProducer что бы добавить трейса и метрик
func WrapSyncProducer(saramaConfig *sarama.Config, producer sarama.SyncProducer, opts ...Option) SyncProducer {
	cfg := newConfig(opts...)

	return &syncProducer{
		SyncProducer: producer,
		cfg:          cfg,
		saramaConfig: saramaConfig,
	}
}

// msgPayloadSize возвращает приблизительную оценку размера сообщения в байтах.
//
// Для кафки версии <= 0.10, размер сообщения:
// ~ 4(crc32) + 8(timestamp) + 4(key len) + 4(value len) + 4(message len) + 1(attrs) + 1(magic).
//
// Для кафки версии >= 0.11, размер сообщения с кодировкой varint равен:
// ~ 5 * (crc32, key len, value len, message len, attrs) + timestamp + 1 byte (magic).
// + header key + header value + header key len + header value len.
func msgPayloadSize(msg *sarama.ProducerMessage, kafkaVersion sarama.KafkaVersion) int {
	maximumRecordOverhead := 5*binary.MaxVarintLen32 + binary.MaxVarintLen64 + 1
	producerMessageOverhead := 26
	version := 1
	if kafkaVersion.IsAtLeast(sarama.V0_11_0_0) {
		version = 2
	}
	size := producerMessageOverhead
	if version >= 2 {
		size = maximumRecordOverhead
		for _, h := range msg.Headers {
			size += len(h.Key) + len(h.Value) + 2*binary.MaxVarintLen32
		}
	}
	if msg.Key != nil {
		size += msg.Key.Length()
	}
	if msg.Value != nil {
		size += msg.Value.Length()
	}
	return size
}

func startProducerSpan(ctx context.Context, cfg config, version sarama.KafkaVersion, msg *sarama.ProducerMessage) trace.Span {
	attrs := []attribute.KeyValue{
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationKindTopic,
		semconv.MessagingDestinationName(msg.Topic),
		semconv.MessagingMessagePayloadSizeBytes(msgPayloadSize(msg, version)),
		semconv.MessagingOperationPublish,
	}
	opts := []trace.SpanStartOption{
		trace.WithAttributes(attrs...),
		trace.WithSpanKind(trace.SpanKindProducer),
	}
	_, span := cfg.Tracer.Start(ctx, fmt.Sprintf("%s publish", msg.Topic), opts...)

	return span
}

func finishProducerSpan(span trace.Span, partition int32, offset int64, err error) {
	span.SetAttributes(
		semconv.MessagingMessageID(strconv.FormatInt(offset, 10)),
		semconv.MessagingKafkaDestinationPartition(int(partition)),
	)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
