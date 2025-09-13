package types

type FilterType string

const (
	WalletFilter FilterType = "WALLET"
	DexFilter    FilterType = "DEX"
	CoinFilter   FilterType = "COIN"
)
