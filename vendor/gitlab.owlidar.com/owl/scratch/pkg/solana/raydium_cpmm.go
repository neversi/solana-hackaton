package solana

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

const AMM_CONFIG_SEED = "amm_config"

const CPMM_AMM_CONFIG_LEN = 236

type AmmConfig struct {
	Bump              uint8
	DisableCreatePool bool
	Index             uint16
	TradeFeeRate      uint64
	ProtocolFeeRate   uint64
	FundFeeRate       uint64
	CreatePoolFee     uint64
	ProtocolOwner     solana.PublicKey
	FundOwner         solana.PublicKey

	Padding [16]uint64
}

func (ac *AmmConfig) Name() string {
	return "raydium_cpmm_amm_config"
}

func (ac *AmmConfig) Unpack(src []byte) error {
	return nil
}

var RaydiumCpmmNew = solana.MustPublicKeyFromBase58("CPMMoo8L3F4NbTegBCKVNunggL7H1ZpdTHKxQB5qKP1C")

const (
	POOL_SEED         = "pool"
	POOL_LP_MINT_SEED = "pool_lp_mint"
	POOL_VAULT_SEED   = "pool_vault"
)

// https://github.com/raydium-io/raydium-cp-swap/blob/master/programs/cp-swap/src/states/pool.rs
// / CHECK: Initialize an account to store the pool state
// / PDA account:
// / seeds = [
// /     POOL_SEED.as_bytes(),
// /     amm_config.key().as_ref(),
// /     token_0_mint.key().as_ref(),
// /     token_1_mint.key().as_ref(),
// / ],
type PoolState struct {
	AmmConfig   solana.PublicKey
	PoolCreator solana.PublicKey
	Token0Vault solana.PublicKey
	Token1Vault solana.PublicKey

	LPMint     solana.PublicKey
	Token0Mint solana.PublicKey
	Token1Mint solana.PublicKey

	Token0Program solana.PublicKey
	Token1Program solana.PublicKey

	ObservationAccount solana.PublicKey

	AuthBump uint8
	// swap,withdraw,deposit, 0 - enable, 1 - disable
	// bitwise repr
	Status uint8

	LPMintDecimals uint8
	Mint0Decimals  uint8
	Mint1Decimals  uint8

	LpSupply uint64

	ProtocolFeesToken0 uint64
	ProtocolFeesToken1 uint64

	FundFeesToken0 uint64
	FundFeesToken1 uint64

	OpenTime    uint64
	RecentEpoch uint64

	Padding [31]uint64
}

func (ps *PoolState) Name() string {
	return "raydium_cpmm_pool_state"
}

var PoolStateCPMMDisc = GetAnchorDiscriminator("account", "PoolState")
var AmmConfigCPMMDisc = GetAnchorDiscriminator("account", "AmmConfig")

func (ps *PoolState) Unpack(src []byte) error {
	var err error
	reader := bytes.NewReader(src)

	disc := [8]byte{}
	_, err = reader.Read(disc[:])
	if err != nil {
		return err
	}

	if disc != PoolStateCPMMDisc {
		return fmt.Errorf(
			"invalid discriminator %v, should be %v",
			disc,
			PoolStateCPMMDisc,
		)
	}

	ps.AmmConfig, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.PoolCreator, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token0Vault, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token1Vault, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.LPMint, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token0Mint, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token1Mint, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token0Program, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.Token1Program, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.ObservationAccount, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	ps.AuthBump, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.Status, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.LPMintDecimals, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.Mint0Decimals, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.Mint1Decimals, err = readUint8(reader)
	if err != nil {
		return err
	}

	ps.LpSupply, err = readUint64(reader)
	if err != nil {
		return err
	}

	ps.ProtocolFeesToken0, err = readUint64(reader)
	if err != nil {
		return err
	}

	ps.ProtocolFeesToken1, err = readUint64(reader)
	if err != nil {
		return err
	}

	ps.OpenTime, err = readUint64(reader)
	if err != nil {
		return err
	}

	ps.RecentEpoch, err = readUint64(reader)
	if err != nil {
		return err
	}

	// TODO read paddings

	return nil
}

func GeneratePoolStatePDA(ammConfig, token0, token1 solana.PublicKey) (*solana.PublicKey, error) {
	tokens := solana.PublicKeySlice{token0, token1}
	tokens.Sort()
	seeds := [][]byte{
		[]byte(POOL_SEED),
		ammConfig.Bytes(),
		tokens[0].Bytes(),
		tokens[1].Bytes(),
	}

	pda, _, err := solana.FindProgramAddress(seeds, RaydiumCpmmNew)
	if err != nil {
		return nil, err
	}

	return pda.ToPointer(), nil
}

type LPChangeEvent struct {
	PoolID            solana.PublicKey
	LPAmountBefore    uint64
	TokenVault0Before uint64
	TokenVault1Before uint64
	Token0Amount      uint64
	Token1Amount      uint64
	Token0TransferFee uint64
	Token1TransferFee uint64

	// 0 - deposit, 1 - withdraw
	ChangeType uint8
}

type SwapEvent struct {
	PoolID            solana.PublicKey
	InputVaultBefore  uint64
	OutputVaultBefore uint64
	InputAmount       uint64
	OutputAmount      uint64
	InputTransferFee  uint64
	OutputTransferFee uint64

	BaseInput bool
}

func ParseSwapEvents(logs []string) ([]SwapEvent, error) {
	events := []SwapEvent{}
	cpmmSwaps := 0
	for i := range logs {
		idx := strings.Index(logs[i], RaydiumCpmmNew.String())
		if idx != -1 {
			cpmmSwaps++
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

		se := SwapEvent{}
		if err := se.Unpack(rawBody); err != nil {
			continue
		}
		if cpmmSwaps > 0 {
			events = append(events, se)
			cpmmSwaps--
		}
	}

	return events, nil
}

var SwapDiscriminator = GetAnchorDiscriminator("event", "SwapEvent")

// borsh
func (se *SwapEvent) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid log")
	}
	disc := src[:8]

	for i := range disc {
		if disc[i] != SwapDiscriminator[i] {
			return errors.New("not swap event")
		}
	}

	borshDec := bin.NewBorshDecoder(src[8:])
	if err := borshDec.Decode(se); err != nil {
		return err
	}

	return nil
	var err error
	reader := bytes.NewReader(src)
	se.PoolID, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	if se.InputVaultBefore, err = readUint64(reader); err != nil {
		return err
	}

	if se.OutputVaultBefore, err = readUint64(reader); err != nil {
		return err
	}

	if se.InputAmount, err = readUint64(reader); err != nil {
		return err
	}

	if se.OutputAmount, err = readUint64(reader); err != nil {
		return err
	}

	if se.InputTransferFee, err = readUint64(reader); err != nil {
		return err
	}

	if se.OutputTransferFee, err = readUint64(reader); err != nil {
		return err
	}

	var u8 uint8
	if u8, err = readUint8(reader); err != nil {
		return err
	}

	se.BaseInput = u8 == 1

	return nil
}

var SwapBaseInputDiscriminator = GetAnchorDiscriminator("global", "swap_base_input")
var SwapBaseOutputDiscriminator = GetAnchorDiscriminator("global", "swap_base_output")

type CpmmSwapInstruction struct {
	PoolStateIndex int
	PoolState      solana.PublicKey

	MintInputIndex  int
	MintInput       solana.PublicKey
	MintOutputIndex int
	MintOutput      solana.PublicKey
}

func (ci *CpmmSwapInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) bool {
	if !([8]byte(instr.Data[:8]) == SwapBaseInputDiscriminator ||
		[8]byte(instr.Data[:8]) == SwapBaseOutputDiscriminator) {
		return false
	}

	lenAccs := len(tx.Message.AccountKeys)

	ci.PoolStateIndex = int(instr.Accounts[3])
	if ci.PoolStateIndex < lenAccs {
		ci.PoolState = tx.Message.AccountKeys[ci.PoolStateIndex]
	}

	ci.MintInputIndex = int(instr.Accounts[10])
	if ci.MintInputIndex < lenAccs {
		ci.MintInput = tx.Message.AccountKeys[ci.MintInputIndex]
	}

	ci.MintOutputIndex = int(instr.Accounts[11])
	if ci.MintOutputIndex < lenAccs {
		ci.MintOutput = tx.Message.AccountKeys[ci.MintOutputIndex]
	}

	return true
}

func GetAnchorDiscriminator(namespace, object string) [8]byte {
	s := []byte(namespace + ":" + object)
	hash := sha256.Sum256(s)
	return [8]byte(hash[:8])
}
