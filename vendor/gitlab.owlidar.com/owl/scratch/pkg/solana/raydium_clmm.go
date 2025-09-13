package solana

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

var RaydiumCLMM = solana.MustPublicKeyFromBase58("CAMMCzo5YL8w4VFF8KVHrK22GGUsp5VTaW7grrKgrWqK")

type PoolStateCLMM struct {
	Bump uint8

	AmmConfig solana.PublicKey
	Owner     solana.PublicKey
	Mint0     solana.PublicKey
	Mint1     solana.PublicKey

	TokenVault0 solana.PublicKey
	TokenVault1 solana.PublicKey

	Observation solana.PublicKey

	MintDecimals0 uint8
	MintDecimals1 uint8

	TickSpacing uint16

	Liquidity *bin.Uint128
	SqrtPrice *bin.Uint128

	TickCurrent int32

	// TODO add other information
}

func (ps *PoolStateCLMM) Name() string {
	return "raydium_clmm_pool_state"
}

var PoolStateCLMMDisc = GetAnchorDiscriminator("account", "PoolState")
var AmmConfigCLMMDisc = GetAnchorDiscriminator("account", "AmmConfig")

// PDA of `[POOL_SEED, config, token_mint_0, token_mint_1]`
func (ps *PoolStateCLMM) Unpack(src []byte) error {
	var err error
	reader := bytes.NewReader(src)

	disc := [8]byte{}
	_, err = reader.Read(disc[:])
	if err != nil {
		return err
	}

	if disc != PoolStateCLMMDisc {
		return fmt.Errorf(
			"invalid discriminator %v, should be %v",
			disc,
			PoolStateCLMMDisc,
		)
	}

	ps.Bump, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.AmmConfig, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Owner, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Mint0, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Mint1, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.TokenVault0, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.TokenVault1, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Observation, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.MintDecimals0, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.MintDecimals1, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.TickSpacing, err = readUint16(reader)
	if err != nil {
		return err
	}

	ps.Liquidity, err = readUint128(reader)
	if err != nil {
		return err
	}

	ps.SqrtPrice, err = readUint128(reader)
	if err != nil {
		return err
	}

	ps.TickCurrent, err = readInt32(reader)
	if err != nil {
		return err
	}

	return nil
}

const CLMM_AMM_CONFIG_LEN = 8 + 1 + 2 + 32 + 4 + 4 + 2 + 64

type SwapEventCLMM struct {
	PoolState solana.PublicKey
	Sender    solana.PublicKey
	TokenAcc0 solana.PublicKey
	TokenAcc1 solana.PublicKey

	Amount0      uint64
	TransferFee0 uint64
	Amount1      uint64
	TransferFee1 uint64

	ZeroForOne bool

	SqrtPrice *bin.Uint128
	Liquidity *bin.Uint128

	Tick int32
}

// borsh
func (se *SwapEventCLMM) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid log")
	}
	disc := [8]byte(src[:8])

	if disc != SwapDiscriminator {
		return errors.New("not swap event")
	}
	se.SqrtPrice = bin.NewUint128BigEndian()
	se.Liquidity = bin.NewUint128BigEndian()
	borshDec := bin.NewBorshDecoder(src[8:])
	if err := borshDec.Decode(se); err != nil {
		return err
	}

	return nil
}

func ParseSwapEventsCLMM(logs []string) ([]SwapEventCLMM, error) {
	events := []SwapEventCLMM{}
	clmmSwaps := 0
	for i := range logs {
		idx := strings.Index(logs[i], RaydiumCLMM.String())
		if idx != -1 {
			clmmSwaps++
			continue
		}
		idx = strings.Index(logs[i], "Program data: ")
		if idx == -1 {
			continue
		}

		src := strings.TrimLeft(logs[i], "Program data: ")

		rawBody, err := base64.StdEncoding.DecodeString(src)
		if err != nil {
			continue
		}

		se := SwapEventCLMM{}
		if err := se.Unpack(rawBody); err != nil {
			continue
		}
		if clmmSwaps > 0 {
			events = append(events, se)
			clmmSwaps--
		}
	}

	return events, nil
}

var SwapV2 = GetAnchorDiscriminator("global", "swap_v2")
var SwapV1 = GetAnchorDiscriminator("global", "swap")

type CLMMSwapInstruction struct {
	PoolStateIndex int
	PoolState      solana.PublicKey

	MintInputIndex  int
	MintInput       solana.PublicKey
	MintOutputIndex int
	MintOutput      solana.PublicKey
}

// var SwapRouter = GetAnchorDiscriminator("global", "swap_router_base_in")

func (ci *CLMMSwapInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) bool {
	if !([8]byte(instr.Data[:8]) == SwapV2) {
		// [8]byte(instr.Data[:8]) == SwapV1) {
		// [8]byte(instr.Data[:8]) == SwapRouter) {
		return false
	}

	lenAccs := len(tx.Message.AccountKeys)

	ci.PoolStateIndex = int(instr.Accounts[2])
	if ci.PoolStateIndex < lenAccs {
		ci.PoolState = tx.Message.AccountKeys[ci.PoolStateIndex]
	}

	ci.MintInputIndex = int(instr.Accounts[11])
	if ci.MintInputIndex < lenAccs {
		ci.MintInput = tx.Message.AccountKeys[ci.MintInputIndex]
	}

	ci.MintOutputIndex = int(instr.Accounts[12])
	if ci.MintOutputIndex < lenAccs {
		ci.MintOutput = tx.Message.AccountKeys[ci.MintOutputIndex]
	}

	return true
}
