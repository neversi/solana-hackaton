package metrics_collector

import (
	"context"
	"slices"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/metrics"
	pb "github.com/neversi/solana-hackaton/metrics_collector/pkg/pb/metrics_collector"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedMetricsCollectorServer
	logger     scratchLogger.Logger
	collectors *metrics.Collectors
	startTime  time.Time
}

func NewServer(logger scratchLogger.Logger) *Server {
	return &Server{
		logger:     logger,
		collectors: metrics.GetCollectors(),
		startTime:  time.Now(),
	}
}

var (
	metricsNames = []string{
		"trading_info_unique_wallets",
		"trading_info_overall_rows",
		"token_mcap_data_unique_tokens",
		"wallet_info_unique_wallets",
		"wallet_info_overall_rows",
		"endpoint_data_unique_wallets",
		"endpoint_data_overall_rows",
	}
)

func (s *Server) GetMetrics(ctx context.Context, req *pb.MetricsRequest) (*pb.MetricsResponse, error) {
	s.logger.Debug(ctx, "getting metrics via gRPC")

	// Gather metrics from Prometheus registry
	metricFamilies, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		s.logger.Error(ctx, "failed to gather metrics", "error", err)
		return nil, err
	}

	var responseMetrics []*pb.Metric

	for _, mf := range metricFamilies {
		metricName := mf.GetName()

		if !slices.Contains(metricsNames, metricName) {
			continue
		}

		for _, m := range mf.GetMetric() {
			metric := &pb.Metric{
				Name: metricName,
			}

			// Extract table name from labels
			var tableName string
			for _, label := range m.GetLabel() {
				if label.GetName() == "table" {
					tableName = label.GetValue()
					break
				}
			}
			metric.Table = tableName

			switch mf.GetType() {
			case dto.MetricType_COUNTER:
				metric.Value = m.GetCounter().GetValue()
			case dto.MetricType_GAUGE:
				metric.Value = m.GetGauge().GetValue()
			case dto.MetricType_HISTOGRAM:
				metric.Value = float64(m.GetHistogram().GetSampleCount())
			case dto.MetricType_SUMMARY:
				metric.Value = float64(m.GetSummary().GetSampleCount())
			default:

				continue
			}

			responseMetrics = append(responseMetrics, metric)
		}
	}

	s.logger.Debug(ctx, "filtered custom metrics", "count", len(responseMetrics))

	return &pb.MetricsResponse{
		Metrics:   responseMetrics,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (s *Server) Register(_ context.Context, _ *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterMetricsCollectorServer(register, s)
	return nil
}
