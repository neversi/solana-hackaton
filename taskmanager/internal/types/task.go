package types

type TaskStatus string

const (
	StatusFailed     TaskStatus = "FAILED"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusCreated    TaskStatus = "CREATED"
	StatusCompleted  TaskStatus = "COMPLETED"
)

type BlockchainType string

const (
	BlockchainSolana   BlockchainType = "SOLANA"
	BlockchainEthereum BlockchainType = "ETHEREUM"
)

type Priority string

const (
	PriorityHigh   Priority = "HIGH"
	PriorityMedium Priority = "MEDIUM"
	PriorityLow    Priority = "LOW"
)
