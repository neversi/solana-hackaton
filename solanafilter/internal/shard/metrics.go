package shard

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type StageMetrics struct {
	StageQueueLength     *prometheus.GaugeVec
	TxProcessingDuration *prometheus.HistogramVec
}

var StageMetricsInstance StageMetrics

func InitStageMetrics() {
	StageMetricsInstance = StageMetrics{
		StageQueueLength: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Subsystem: "shard_filter",
			Name:      "stage_queue_length",
		}, []string{"stage"}),
		TxProcessingDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Subsystem: "shard_filter",
				Name:      "transaction_processing_time_per_stage",
				Buckets:   prometheus.DefBuckets,
			}, []string{"stage"},
		),
	}
}
