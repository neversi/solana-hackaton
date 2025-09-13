package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type SolanaSlot struct {
	LeaderReelectCounter *prometheus.GaugeVec
}

type SolanaBlock struct {
	LeaderReelectCounter *prometheus.GaugeVec
}

var SolanaSlotMetrics SolanaSlot
var SolanaBlockMetrics SolanaBlock

func InitSolanaSlotMetrics() {
	SolanaSlotMetrics = SolanaSlot{
		LeaderReelectCounter: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "solanaslot",
				Name:      "leader_reelect_counter",
			}, []string{}),
	}
}

func InitSolanaBlockMetrics() {
	SolanaBlockMetrics = SolanaBlock{
		LeaderReelectCounter: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "solanablock",
				Name:      "leader_reelect_counter",
			}, []string{}),
	}
}
