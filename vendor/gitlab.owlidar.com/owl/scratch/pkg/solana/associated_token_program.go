package solana

import (
	"bytes"
	"encoding/binary"

	"github.com/gagliardetto/solana-go"
	"github.com/goccy/go-json"
)

const Create uint8 = 0
const CreateIdempotent uint8 = 1

type AssociatedTokenAccountInstruction struct {
	Tag            uint8
	Funder         solana.PublicKey
	FunderAccIndex int

	Wallet         solana.PublicKey
	WalletAccIndex int

	TokenAcc      solana.PublicKey
	TokenAccIndex int

	Mint    solana.PublicKey
	MintIdx int
}

func (a *AssociatedTokenAccountInstruction) Unpack(src []byte) error {
	if len(src) == 0 {
		a.Tag = Create
		return nil
	}
	var u8 uint8
	reader := bytes.NewReader(src)

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return err
	}

	a.Tag = u8

	return nil
}

func (a *AssociatedTokenAccountInstruction) ParseAccounts(tx *solana.Transaction, instr *solana.CompiledInstruction) error {
	lenAccs := len(tx.Message.AccountKeys)

	a.FunderAccIndex = int(instr.Accounts[0])
	if a.FunderAccIndex < lenAccs {
		a.Funder = tx.Message.AccountKeys[a.FunderAccIndex]
	}

	a.TokenAccIndex = int(instr.Accounts[1])
	if a.TokenAccIndex < lenAccs {
		a.TokenAcc = tx.Message.AccountKeys[a.TokenAccIndex]
	}

	a.WalletAccIndex = int(instr.Accounts[2])
	if a.WalletAccIndex < lenAccs {
		a.Wallet = tx.Message.AccountKeys[a.WalletAccIndex]
	}

	a.MintIdx = int(instr.Accounts[3])
	if a.MintIdx < lenAccs {
		a.Mint = tx.Message.AccountKeys[a.MintIdx]
	}

	return nil
}

func (a *AssociatedTokenAccountInstruction) UnmarshalJSON(src []byte) error {
	rj := RawJSON{}

	if err := json.Unmarshal(src, &rj); err != nil {
		return err
	}

	switch rj.InstructionType {
	case "createIdempotent":
		a.Funder = solana.MustPublicKeyFromBase58(rj.Info["source"].(string))
		a.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		a.Wallet = solana.MustPublicKeyFromBase58(rj.Info["wallet"].(string))
		a.TokenAcc = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
	case "create":
		a.Funder = solana.MustPublicKeyFromBase58(rj.Info["source"].(string))
		a.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		a.Wallet = solana.MustPublicKeyFromBase58(rj.Info["wallet"].(string))
		a.TokenAcc = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
	}

	return nil
}
