package tracing

import (
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc/metadata"
)

type sampler struct {
	metadataKey string
}

func NewCustomSampler(mdKey string) sdktrace.Sampler {
	return sampler{
		metadataKey: mdKey,
	}
}

func newSamplingResult(isSample bool, p sdktrace.SamplingParameters) sdktrace.SamplingResult {
	if isSample {
		return sdktrace.AlwaysSample().ShouldSample(p)
	}
	return sdktrace.NeverSample().ShouldSample(p)
}

func (s sampler) ShouldSample(parameters sdktrace.SamplingParameters) sdktrace.SamplingResult {
	// Read metadata from client.
	md, ok := metadata.FromIncomingContext(parameters.ParentContext)
	if !ok {
		return newSamplingResult(false, parameters)
	}

	if _, ok := md[s.metadataKey]; ok {
		return newSamplingResult(true, parameters)
	}

	return newSamplingResult(false, parameters)
}

func (s sampler) Description() string {
	return "i am custom sampler :)"
}
