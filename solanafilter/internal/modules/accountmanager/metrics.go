package accountmanager

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type accountManagerMetrics struct {
	AccountsPerRequest prometheus.Histogram
	AccountsPerFetch   prometheus.Histogram
}

func newAccountManagerMetrics() *accountManagerMetrics {
	return &accountManagerMetrics{
		AccountsPerRequest: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Subsystem: "account_manager",
				Name:      "accounts_per_request",
				Buckets:   prometheus.LinearBuckets(0, 10, 10),
			},
		),
		AccountsPerFetch: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Subsystem: "account_manager",
				Name:      "accounts_per_fetch",
				Buckets:   prometheus.LinearBuckets(0, 10, 10),
			},
		),
	}
}
