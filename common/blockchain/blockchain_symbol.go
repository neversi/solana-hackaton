package blockchain

type BlockchainSymbol string

const (
	EthereumSymbol BlockchainSymbol = "ETH"
	SolanaSymbol   BlockchainSymbol = "SOL"
	TonSymbol      BlockchainSymbol = "TON"
	BaseSymbol     BlockchainSymbol = "BASE"
	BinanceSymbol  BlockchainSymbol = "BSC"
	BitcoinSymbol  BlockchainSymbol = "BTC"
)

func (b BlockchainSymbol) String() string {
	return string(b)
}

func (b BlockchainSymbol) IsValid() bool {
	switch b {
	case EthereumSymbol:
		return true
	case SolanaSymbol:
		return true
	case TonSymbol:
		return true
	case BaseSymbol:
		return true
	case BinanceSymbol:
		return true
	default:
		return false
	}
}
