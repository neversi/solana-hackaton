// Package metric предоставляет методы метрик для nats
package metric

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const (
	natsSubjectAttr = "nats_subject"
)

var (
	natsMessagesSent       metric.Int64Counter
	natsMessagesSendErrors metric.Int64Counter
	natsMessagesReceived   metric.Int64Counter
)

func init() {
	meter := otel.Meter("scratch")

	var err error

	natsMessagesSent, err = meter.Int64Counter(
		"nats_messages_sent_total",
		metric.WithDescription("Количество успешно отправленных сообщений через NATS"),
	)
	if err != nil {
		log.Fatal(err)
	}

	natsMessagesSendErrors, err = meter.Int64Counter(
		"nats_messages_send_errors_total",
		metric.WithDescription("Количество ошибок при отправке сообщений через NATS"),
	)
	if err != nil {
		log.Fatal(err)
	}

	natsMessagesReceived, err = meter.Int64Counter(
		"nats_messages_received_total",
		metric.WithDescription("Количество успешно полученных сообщений через NATS"),
	)
	if err != nil {
		log.Fatal(err)
	}
}

// AddNatsMessagesSentCount запись метрики в случае успешной публикации сообщения
func AddNatsMessagesSentCount(ctx context.Context, subject string, incr int64) {
	natsMessagesSent.Add(ctx, incr, metric.WithAttributes(
		attribute.String(natsSubjectAttr, subject),
	))
}

// AddNatsMessagesSendErrors запись метрик в случае провала публикации сообщения
func AddNatsMessagesSendErrors(ctx context.Context, subject string, incr int64) {
	natsMessagesSendErrors.Add(ctx, incr, metric.WithAttributes(
		attribute.String(natsSubjectAttr, subject),
	))
}

// AddNatsMessagesReceivedCount запись метрики в случае получения сообщения
func AddNatsMessagesReceivedCount(ctx context.Context, subject string, incr int64) {
	natsMessagesReceived.Add(ctx, incr, metric.WithAttributes(
		attribute.String(natsSubjectAttr, subject),
	))
}
