package otel

import (
	"context"
	"time"

	"gitlab.owlidar.com/owl/scratch/pkg/otel/meter"
	"gitlab.owlidar.com/owl/scratch/pkg/otel/tracing"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

type Configer interface {
	GetAppName() string
	GetAppVersion() string
	GetBatchTimeout() time.Duration
}

func SetupOTelSDK(ctx context.Context, cfg Configer) (shutdown func(context.Context) error, err error) {
	// Set up propagator.
	otel.SetTextMapPropagator(newPropagator())
	// Create Resources
	res, err := newResources(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// Set up tracing.
	grpcTraceExporter, err := tracing.NewTraceExpGRPC(ctx, cfg)
	if err != nil {
		return nil, err
	}

	sentryTraceExporter := tracing.NewTraceExpSentry()

	tracerProvider, err := tracing.NewTraceProvider(
		res,
		grpcTraceExporter,
		sentryTraceExporter,
	)
	if err != nil {
		return nil, err
	}
	otel.SetTracerProvider(tracerProvider)

	// Set up metric.
	promExp, err := meter.NewMeterExpProm()
	if err != nil {
		return nil, err
	}
	meterProvider, err := meter.NewMeterProvider(res, promExp)
	if err != nil {
		return nil, err
	}
	otel.SetMeterProvider(meterProvider)

	return nil, nil
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newResources(ctx context.Context, cfg Configer) (*resource.Resource, error) {
	return resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceName(cfg.GetAppName()),
			semconv.ServiceVersion(cfg.GetAppVersion()),
		),
	)
}
