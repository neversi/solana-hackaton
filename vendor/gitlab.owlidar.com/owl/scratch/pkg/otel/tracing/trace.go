package tracing

import (
	"context"
	"time"

	sentryotel "github.com/getsentry/sentry-go/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type Configer interface {
	GetAppName() string
	GetAppVersion() string
	GetBatchTimeout() time.Duration
}

func NewTraceProvider(res *resource.Resource, traceExporters ...sdktrace.SpanProcessor) (*sdktrace.TracerProvider, error) {
	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.NeverSample()),
	)

	for _, te := range traceExporters {
		traceProvider.RegisterSpanProcessor(te)
	}

	return traceProvider, nil
}

func NewTraceExpGRPC(ctx context.Context, cfg Configer) (sdktrace.SpanProcessor, error) {
	client := otlptracegrpc.NewClient(
		otlptracegrpc.WithInsecure(),
	)
	traceExporter, err := otlptrace.New(ctx, client)
	if err != nil {
		return nil, err
	}

	return sdktrace.NewBatchSpanProcessor(traceExporter,
		sdktrace.WithBatchTimeout(cfg.GetBatchTimeout())), nil
}

func NewTraceExpSentry() sdktrace.SpanProcessor {
	return sentryotel.NewSentrySpanProcessor()
}
