package blockchain

type Blockchain interface {
	GetName() BlockchainName
	GetSymbol() BlockchainSymbol
}

var AvailableBlockchains = map[BlockchainSymbol]Blockchain{
	EthereumSymbol: &ethereum{},
	SolanaSymbol:   &solana{},
	BaseSymbol:     &base{},
	BinanceSymbol:  &bsc{},
	BitcoinSymbol:  &bitcoin{},
}

// MARK: - ethereum

type ethereum struct{}

func (e *ethereum) GetName() BlockchainName {
	return EthereumName
}

func (e *ethereum) GetSymbol() BlockchainSymbol {
	return EthereumSymbol
}

// MARK: - solana

type solana struct{}

func (e *solana) GetName() BlockchainName {
	return SolanaName
}

func (e *solana) GetSymbol() BlockchainSymbol {
	return SolanaSymbol
}

// MARK: - bitcoin

type bitcoin struct{}

func (e *bitcoin) GetName() BlockchainName {
	return BitcoinName
}

func (e *bitcoin) GetSymbol() BlockchainSymbol {
	return BitcoinSymbol
}

// MARK: - base

type base struct{}

func (e *base) GetName() BlockchainName {
	return BaseName
}

func (e *base) GetSymbol() BlockchainSymbol {
	return BaseSymbol
}

// MARK: - bsc

type bsc struct{}

func (e *bsc) GetName() BlockchainName {
	return BinanceName
}

func (e *bsc) GetSymbol() BlockchainSymbol {
	return BinanceSymbol
}
