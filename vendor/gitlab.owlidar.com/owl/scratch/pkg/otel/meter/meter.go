package meter

import (
	"go.opentelemetry.io/otel/sdk/resource"

	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/sdk/metric"
)

func NewMeterExpProm() (metric.Reader, error) {
	return prometheus.New(
		prometheus.WithoutScopeInfo(),
	)
}

func NewMeterProvider(res *resource.Resource, readers ...metric.Reader) (*metric.MeterProvider, error) {
	opts := newMeterReadOpts(readers)
	opts = append(opts, metric.WithResource(res))
	meterProvider := metric.NewMeterProvider(opts...)

	return meterProvider, nil
}

func newMeterReadOpts(readers []metric.Reader) []metric.Option {
	var opts = make([]metric.Option, 0, len(readers)+1)

	for _, reader := range readers {
		opts = append(opts, metric.WithReader(reader))
	}

	return opts
}
