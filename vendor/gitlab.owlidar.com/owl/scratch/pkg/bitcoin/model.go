package bitcoin

import (
	"github.com/goccy/go-json"

	"github.com/golang/protobuf/ptypes/timestamp"
)

type LatestBlock struct {
	Hash string        `json:"hash"`
	Time int64         `json:"time"`
	Txs  []Transaction `json:"tx"`
}

type LatestBlockHash struct {
	Hash string `json:"hash"`
}

type TransactionInput struct {
	Sequence     int64  `json:"sequence"`
	Witness      string `json:"witness"`
	Script       string `json:"script"`
	Index        int    `json:"index"`
	PrevOutAddr  string `json:"prev_out_addr"`
	PrevOutValue int64  `json:"prev_out_value"`
}

type TransactionOutput struct {
	Value   int64  `json:"value"`
	Addr    string `json:"addr"`
	Spent   bool   `json:"spent"`
	Script  string `json:"script"`
	SpentBy string `json:"spent_by"`
}

type Transaction struct {
	Hash    string              `json:"hash"`
	Time    int64               `json:"time"`
	Inputs  []TransactionInput  `json:"inputs"`
	Outputs []TransactionOutput `json:"out"`
	ChainID int64               `json:"tx_index"`
	RBF     bool                `json:"rbf"`
}

type Transactions struct {
	Txs []Transaction `json:"txs"`
}

type TransactionGeneral struct {
	Time    *timestamp.Timestamp `protobuf:"bytes,1,opt,name=Time,proto3" json:"Time,omitempty"`
	From    string               `protobuf:"bytes,2,opt,name=From,proto3" json:"From,omitempty"`
	To      string               `protobuf:"bytes,3,opt,name=To,proto3" json:"To,omitempty"`
	Value   int64                `protobuf:"varint,4,opt,name=Value,proto3" json:"Value,omitempty"`
	Input   []byte               `protobuf:"bytes,5,opt,name=Input,proto3" json:"Input,omitempty"`
	TxHash  string               `protobuf:"bytes,6,opt,name=Hash,proto3" json:"Hash,omitempty"`
	ChainID int64                `protobuf:"varint,7,opt,name=ChainID,proto3" json:"ChainID,omitempty"`
}

func (b *LatestBlock) ParseBytes(dataBytes []byte) error {
	return json.Unmarshal(dataBytes, b)
}

func (t *Transactions) ParseBytes(dataBytes []byte) error {
	return json.Unmarshal(dataBytes, t)
}

func (h *LatestBlockHash) ParseBytes(dataBytes []byte) error {
	return json.Unmarshal(dataBytes, h)
}
