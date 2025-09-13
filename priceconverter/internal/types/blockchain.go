package types

type Blockchain string

const (
	Ethereum Blockchain = "Ethereum"
	Solana   Blockchain = "Solana"
)

func (b *Blockchain) String() string {
	switch *b {
	case Ethereum:
		return "Ethereum"
	case Solana:
		return "Solana"
	default:
		return "Unknown"
	}
}
