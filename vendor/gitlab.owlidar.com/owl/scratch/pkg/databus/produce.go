package databus

import (
	"context"

	oteladapter "gitlab.owlidar.com/owl/scratch/pkg/databus/otel_adapter"
	"go.opentelemetry.io/otel"
)

func (d *Databus) ProduceOne(ctx context.Context, topic string, message []byte) error {
	// оборачиваем в наш продюсер с трейсом
	producer := oteladapter.WrapSyncProducer(d.saramaConfig,
		d.producer,
		oteladapter.WithTracerProvider(otel.GetTracerProvider()),
	)

	_, _, err := producer.SendMessageWithContext(ctx, topic, message)
	return err
}

func (d *Databus) ProduceMany(ctx context.Context, topic string, messages [][]byte) error {
	// Wrap instrumentation
	producer := oteladapter.WrapSyncProducer(d.saramaConfig,
		d.producer,
		oteladapter.WithTracerProvider(otel.GetTracerProvider()),
	)

	return producer.SendMessagesWithContext(ctx, topic, messages)
}
