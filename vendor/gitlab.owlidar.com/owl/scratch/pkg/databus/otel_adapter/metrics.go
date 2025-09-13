package oteladapter

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

var (
	produceSuccessMessageCount metric.Int64Counter
	produceErrorMessageCount   metric.Int64Counter
	produceLatency             metric.Float64Histogram
	consumeMessageCount        metric.Int64Counter
	consumeMessageDuration     metric.Float64Histogram
	consumeMessageSize         metric.Float64Histogram
)

const (
	labelDone  = "done"
	labelError = "error"
)

func init() {
	meter := otel.Meter("scratch")

	var errMetric error
	produceSuccessMessageCount, errMetric = meter.Int64Counter(
		"databus_produce_message_success_total",
		metric.WithDescription("Считает количество успешно отправленных сообщений"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}

	produceErrorMessageCount, errMetric = meter.Int64Counter(
		"databus_produce_message_error_total",
		metric.WithDescription("Считает количество не успешно отправленных сообщений"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}

	produceLatency, errMetric = meter.Float64Histogram(
		"databus_produce_message_latency_seconds",
		metric.WithDescription("Измеряет длительность отправки сообщение клиентом"),
		metric.WithUnit("seconds"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}

	// ========== Consumer metrics ==========
	consumeMessageDuration, errMetric = meter.Float64Histogram(
		"databus_consume_message_duration_seconds",
		metric.WithDescription("Измеряет задержка между поступлением сообщения и взятием этого сообщения в обработку"),
		metric.WithUnit("seconds"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}

	consumeMessageCount, errMetric = meter.Int64Counter(
		"databus_consume_message_count",
		metric.WithDescription("Считает количество сообщений, которые обрабатываются consumer-ом"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}

	consumeMessageSize, errMetric = meter.Float64Histogram(
		"databus_consume_message_size",
		metric.WithDescription("Измеряет размер сообщений"),
		metric.WithUnit("By"),
	)
	if errMetric != nil {
		log.Fatal(errMetric)
	}
}

func WithStatus(label string) attribute.KeyValue {
	return attribute.KeyValue{
		Key:   "status",
		Value: attribute.StringValue(label),
	}
}

// WithGroupID ID группы с которым производится чтение
func WithGroupID(groupID string) attribute.KeyValue {
	return attribute.KeyValue{
		Key:   "group_id",
		Value: attribute.StringValue(groupID),
	}
}

// ProduceSuccessMessageCountAdd увеличиваем метрику количества отправленных сообщений
func ProduceSuccessMessageCountAdd(ctx context.Context, clientID string, topic string, incr int64) {
	produceSuccessMessageCount.Add(ctx, incr, metric.WithAttributes(
		semconv.MessagingKafkaClientID(clientID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ProduceErrorMessageCountAdd увеличиваем метрику количества не отправленных сообщений по ошибке
func ProduceErrorMessageCountAdd(ctx context.Context, clientID string, topic string, incr int64) {
	produceErrorMessageCount.Add(ctx, incr, metric.WithAttributes(
		semconv.MessagingKafkaClientID(clientID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ProduceLatencyRecord длительность отправки сообщения
func ProduceLatencyRecord(ctx context.Context, clientID string, topic string, duration float64) {
	produceLatency.Record(ctx, duration, metric.WithAttributes(
		semconv.MessagingKafkaClientID(clientID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ConsumeMessageDurationRecord длительность задержки перекладки сообщения
func ConsumeMessageDurationRecord(ctx context.Context, clientID string, topic string, duration float64) {
	consumeMessageDuration.Record(ctx, duration, metric.WithAttributes(
		semconv.MessagingKafkaClientID(clientID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ConsumeDoneMessageCountAdd Добавление сообщения которое успешно обработали
func ConsumeDoneMessageCountAdd(ctx context.Context, topic string, groupID string, incr int) {
	consumeMessageCount.Add(ctx, int64(incr), metric.WithAttributes(
		WithStatus(labelDone),
		WithGroupID(groupID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ConsumeErrorMessageCountAdd Добавление сообщения которое обработали с ошибкой
func ConsumeErrorMessageCountAdd(ctx context.Context, topic string, groupID string, incr int) {
	consumeMessageCount.Add(ctx, int64(incr), metric.WithAttributes(
		WithStatus(labelError),
		WithGroupID(groupID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}

// ConsumeSizeMessageAdd Добавление размера сообщения
func ConsumeSizeMessageAdd(ctx context.Context, topic string, groupID string, incr float64) {
	consumeMessageSize.Record(ctx, incr, metric.WithAttributes(
		WithGroupID(groupID),
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationName(topic),
	))
}
