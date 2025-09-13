package solana

import (
	"github.com/ethereum/go-ethereum/log"
	"github.com/gagliardetto/solana-go"
)

var PumpSwapAMMAddress solana.PublicKey = solana.MustPublicKeyFromBase58("pAMMBay6oceH9fJKBRHGP5D4bD4sWpmSwMn52FMfXEA")

type PumpFunState struct {
}

func (ps *PumpFunState) Unpack(src []byte) error {
	return nil
}

type PumpFunInstruction struct {
	Instruction uint8            // 0:buy, 1:sell
	PoolState   solana.PublicKey // 0
	User        solana.PublicKey // 1
	//Global Config
	BaseMint              solana.PublicKey // 3
	QuoteMint             solana.PublicKey // 4
	UserBaseTokenAccount  solana.PublicKey // 5
	UserQuoteTokenAccount solana.PublicKey // 6
	PoolBaseTokenAccount  solana.PublicKey // 7
	PoolQuoteTokenAccount solana.PublicKey // 8
}

var PumpFunBuyDisc = GetAnchorDiscriminator("global", "buy")   // if buy , Quote into pool, Base out of pool
var PumpFunSellDisc = GetAnchorDiscriminator("global", "sell") // if sell, Quote out of pool, Base into pool

func (pfi *PumpFunInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) bool {
	if !([8]byte(instr.Data[:8]) == PumpFunBuyDisc || [8]byte(instr.Data[:8]) == PumpFunSellDisc) {
		return false
	}

	switch [8]byte(instr.Data[:8]) {
	case PumpFunBuyDisc:
		pfi.Instruction = 0
	case PumpFunSellDisc:
		pfi.Instruction = 1
	default:
		return false
	}

	lenAccs := len(tx.Message.AccountKeys)
	if lenAccs > 17 {
		log.Warn("PumpFunIstruction ParseAccs: lenAccs > 17", "txHash", tx.Signatures[0].String(), "instr", instr)
		return false
	}

	var accId int

	accId = int(instr.Accounts[0])
	if accId < lenAccs {
		pfi.PoolState = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[1])
	if accId < lenAccs {
		pfi.User = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[3])
	if accId < lenAccs {
		pfi.BaseMint = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[4])
	if accId < lenAccs {
		pfi.QuoteMint = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[5])
	if accId < lenAccs {
		pfi.UserBaseTokenAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[6])
	if accId < lenAccs {
		pfi.UserQuoteTokenAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[7])
	if accId < lenAccs {
		pfi.PoolBaseTokenAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[8])
	if accId < lenAccs {
		pfi.PoolQuoteTokenAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	return true
}
