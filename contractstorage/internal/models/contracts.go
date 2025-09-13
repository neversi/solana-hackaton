package models

import "time"

type ContractDataResponse struct {
	Address string
	Data    []byte
}

// ETHContract represents Ethereum contract data
type ETHContract struct {
	Address   string    `bson:"_id"`
	ABI       []byte    `bson:"abi"`      // ABI в формате JSON
	Bytecode  string    `bson:"bytecode"` // Опционально
	Network   string    `bson:"network"`  // eth, base, bsc
	Type      string    `bson:"type"`     // dex or coin
	Name      string    `bson:"name"`     // Uniswap etc...
	Text      string    `bson:"text"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

// ContractRequest ...
type ContractRequest struct {
	Address string `bson:"_id"`
	Network string `bson:"network"` // eth, base, bsc
	Type    string `bson:"type"`    // dex or coin
	Name    string `bson:"name"`
	Text    string `bson:"text"`
}

// TONContract represents TON contract data
type TONContract struct {
	Address   string    `bson:"_id"`
	TLB       string    `bson:"tlb"`     // TL-B схема
	Network   string    `bson:"network"` // mainnet, testnet, etc.
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type SOLDataIDL struct {
	IDL  string `bson:"idl"`
	Slot uint64 `bson:"slot"`
}

// SOLContract represents SOL contract data
type SOLContract struct {
	Address   string       `bson:"_id"`
	Name      string       `bson:"name"`
	Type      string       `bson:"type"`
	Text      string       `bson:"text"`
	HasIDL    bool         `bson:"has_idl"`
	DataIDL   []SOLDataIDL `bson:"data_idl"`
	Symbol    string       `bson:"symbol"`
	Decimals  uint8        `bson:"decimals"`
	ImageURL  string       `bson:"image_url"`
	CreatedAt time.Time    `bson:"created_at"`
	UpdatedAt time.Time    `bson:"updated_at"`
}

type SOLRawContract struct {
	HasIDL  bool
	DataIDL string // json
}

type ListDexRequest struct {
	Network string
}

type Dexes struct {
	Infos []DexInfo
}

type DexInfo struct {
	Address string
	Text    string
	Name    string
}
