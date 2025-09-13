package config

import (
	"time"

	"github.com/gagliardetto/solana-go/rpc"
)

type SolanaCommitmentType string

const (
	FinalizedCommitment SolanaCommitmentType = "finalized"
	ConfirmedCommitment SolanaCommitmentType = "confirmed"
	ProcessedCommitment SolanaCommitmentType = "processed"
)

type SolanaSlotConfig struct {
	LogLevel string `yaml:"log_level" env:"LOG_LEVEL"`

	Redis Redis `yaml:"redis" env:",inline"`
	Kafka Kafka `yaml:"kafka" env:",inline"`

	SolanaCluster SolanaCluster `yaml:"solana_cluster" env:",inline"`

	Slot SolanaSlot `yaml:"slot" env:",inline"`
}

const DefaultBatchSize = 100
const BatchTimeout = 1 * time.Second

// SolanaFetcher blockchain client + kafka consumer + kafka producer
// TODO add proximator
type SolanaFetcher struct {
	LogLevel string `yaml:"log_level" env:"LOG_LEVEL"`

	SolanaCluster SolanaCluster        `yaml:"solana_cluster" env:",inline"`
	Commitment    SolanaCommitmentType `yaml:"commitment_type" env:"SOLANA_FETCHER_COMMITMENT_TYPE"`

	Kafka Kafka `yaml:"kafka" env:",inline"`

	WorkerCount int    `yaml:"worker_count" env:"SOLANA_FETCHER_WORKER_COUNT"`
	SlotGroup   string `yaml:"slot_group" env:"TOPIC_SLOT_GROUP"`

	StartFrom uint64 `yaml:"start_from" env:"SOLANA_FETCHER_START_SLOT"`

	GetParsedTx bool `yaml:"get_parsed_tx" env-default:"false" env:"PARSED_TX"`
}

type SolanaSlot struct {
	StartFrom       uint64               `yaml:"start_from" env:"SOLANA_SLOT_START_FROM" env-default:"0"`
	LeaderKey       string               `yaml:"leader_key" env:"SOLANA_SLOT_LEADER_KEY"`
	CommitedSlotKey string               `yaml:"commited_slot_key" env:"SOLANA_SLOT_COMMITED_SLOT_KEY"`
	Commitment      SolanaCommitmentType `yaml:"commitment_type" env:"SOLANA_SLOT_COMMITMENT_TYPE"`
}

type SolanaCluster struct {
	ClusterName string `yaml:"cluster_name" env:"SOLANA_CLUSTER_NAME"`
	ClusterWS   string `yaml:"cluster_ws" env:"SOLANA_CLUSTER_WS"`
	ClusterRPC  string `yaml:"cluster_rpc" env:"SOLANA_CLUSTER_RPC"`
	RPS         int    `yaml:"rps" env:"SOLANA_CLUSTER_RPS"`
}

func GetCommitmentFromConfig(commitmentType SolanaCommitmentType) rpc.CommitmentType {
	commitmentLevel := rpc.CommitmentConfirmed
	switch commitmentType {
	case FinalizedCommitment:
		commitmentLevel = rpc.CommitmentFinalized
	case ProcessedCommitment:
		commitmentLevel = rpc.CommitmentProcessed
	}

	return commitmentLevel
}
