package solana

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

var UnsupportedOrcaInstructions = errors.New("unsupported orca instruction")

var OrcaWhirlPoolAddress = solana.MustPublicKeyFromBase58("whirLbMiicVdio4qvUfM5KAg6Ct8VwpYzGff3uctyCc")

var WhirpoolDiscriminator = GetAnchorDiscriminator("account", "Whirlpool")

const WHIRLPOOL_LEN = 653

type Whirlpool struct {
	Config solana.PublicKey
	Bump   [1]byte

	TickSpacing     uint16
	TickSpacingSeed [2]byte

	FeeRate         uint16
	ProtocolFeeRate uint16

	Liquidity *bin.Uint128

	SqrtPrice *bin.Uint128

	TickCurrentIndex int32

	ProtocolFeeA uint64
	ProtocolFeeB uint64

	TokenMintA  solana.PublicKey
	TokenVaultA solana.PublicKey

	FeeGrowthA *bin.Uint128

	TokenMintB  solana.PublicKey
	TokenVaultB solana.PublicKey

	FeeGrowthB *bin.Uint128

	// RewardLastUpdatedTimestamp uint64
}

func (w *Whirlpool) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid whirpool")
	}

	disc := [8]byte(src[:8])

	if disc != WhirpoolDiscriminator {
		return errors.New("invalid whirpool discriminator")
	}

	w.Liquidity = bin.NewUint128BigEndian()
	w.SqrtPrice = bin.NewUint128BigEndian()
	w.FeeGrowthA = bin.NewUint128BigEndian()
	w.FeeGrowthB = bin.NewUint128BigEndian()
	borshDec := bin.NewBorshDecoder(src[8:])
	if err := borshDec.Decode(w); err != nil {
		return err
	}

	return nil
}

func (w Whirlpool) Name() string {
	return "whirlpool_pool_state"
}

var WhirlpoolsConfigDiscriminator = GetAnchorDiscriminator("account", "WhirlpoolsConfig")

const WHIRLPOOL_CONFIG_LEN = 108

type WhirlpoolsConfig struct {
	FeeAuthority         solana.PublicKey
	ProtocolFeeAuthority solana.PublicKey
	RewardAuthority      solana.PublicKey

	FeeRate uint16
}

func (wc *WhirlpoolsConfig) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid whirpools config")
	}

	disc := [8]byte(src[:8])

	if disc != WhirlpoolsConfigDiscriminator {
		return errors.New("invalid whirpools config discriminator")
	}

	reader := bytes.NewReader(src[8:])

	var err error
	wc.FeeAuthority, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	wc.ProtocolFeeAuthority, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	wc.RewardAuthority, err = readPublicKey(reader)
	if err != nil {
		return err
	}

	wc.FeeRate, err = readUint16(reader)
	if err != nil {
		return err
	}

	return nil
}

func (wc WhirlpoolsConfig) Name() string {
	return "whirlpools_config"
}

/*
[event]

	pub struct Traded {
	    pub whirlpool: Pubkey,
	    pub a_to_b: bool,
	    pub pre_sqrt_price: u128,
	    pub post_sqrt_price: u128,
	    pub input_amount: u64,
	    pub output_amount: u64,
	    pub input_transfer_fee: u64,
	    pub output_transfer_fee: u64,
	    pub lp_fee: u64,
	    pub protocol_fee: u64,
	}
*/

type OrcaLog struct {
	Type  OrcaInstructionType
	Event TradeEvent
}

type TradeEvent struct {
	Pool              solana.PublicKey
	A2B               bool
	PreSqrtPrice      *bin.Uint128
	PostSqrtPrice     *bin.Uint128
	InputAmount       uint64
	OutputAmount      uint64
	InputTransferFee  uint64
	OutputTransferFee uint64
	LPFee             uint64
	ProtocolFee       uint64
}

var TradeDiscriminator = GetAnchorDiscriminator("event", "Traded")

// borsh
func (se *TradeEvent) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid log")
	}
	disc := [8]byte(src[:8])

	if disc != TradeDiscriminator {
		return errors.New("not swap event")
	}
	se.PreSqrtPrice = bin.NewUint128BigEndian()
	se.PostSqrtPrice = bin.NewUint128BigEndian()
	borshDec := bin.NewBorshDecoder(src[8:])
	if err := borshDec.Decode(se); err != nil {
		return err
	}

	return nil
}

// Instructions

var SwapInstructionDiscriminator = GetAnchorDiscriminator("global", "swap")
var TwoHopSwapInstructionDiscriminator = GetAnchorDiscriminator("global", "two_hop_swap")

var SwapV2InstructionDiscriminator = GetAnchorDiscriminator("global", "swap_v2")
var TwoHopSwapV2InstructionDiscriminator = GetAnchorDiscriminator("global", "two_hop_swap_v2")

type OrcaInstructionType [8]byte

type OrcaInstruction struct {
	Type OrcaInstructionType

	Swap       *OrcaSwapInstruction
	TwoHopSwap *OrcaTwoHopSwapInstruction
}

func (oi *OrcaInstruction) Unpack(src []byte) error {
	if len(src) < 8 {
		return errors.New("invalid log")
	}
	disc := [8]byte(src[:8])

	switch disc {
	case SwapInstructionDiscriminator, SwapV2InstructionDiscriminator:
		swap := OrcaSwapInstruction{}
		if err := swap.Unpack(src[8:]); err != nil {
			return err
		}
		oi.Swap = &swap
	case TwoHopSwapInstructionDiscriminator, TwoHopSwapV2InstructionDiscriminator:
		thSwap := OrcaTwoHopSwapInstruction{}
		if err := thSwap.Unpack(src[8:]); err != nil {
			return err
		}
		oi.TwoHopSwap = &thSwap
	default:
		return UnsupportedOrcaInstructions
	}

	oi.Type = disc

	return nil
}

func (oi *OrcaInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) bool {
	switch oi.Type {
	case SwapInstructionDiscriminator:
		return oi.Swap.ParseAccs(tx, instr, false)
	case SwapV2InstructionDiscriminator:
		return oi.Swap.ParseAccs(tx, instr, true)
	case TwoHopSwapInstructionDiscriminator:
		return oi.TwoHopSwap.ParseAccs(tx, instr, false)
	case TwoHopSwapV2InstructionDiscriminator:
		return oi.TwoHopSwap.ParseAccs(tx, instr, true)
	default:
		return false
	}
}

type OrcaSwapInstruction struct {
	// Context
	WhirlpoolAddress solana.PublicKey

	TokenOwnerA solana.PublicKey
	TokenVaultA solana.PublicKey

	TokenOwnerB solana.PublicKey
	TokenVaultB solana.PublicKey

	// > V2
	TokenMintA solana.PublicKey
	TokenMintB solana.PublicKey
	// < V2

	// Data
	Amount                 uint64
	OtherAmountThreshold   uint64
	SqrtPriceLimit         *bin.Uint128
	AmountSpecifiedIsInput bool
	A2B                    bool
}

func (si *OrcaSwapInstruction) Unpack(src []byte) error {
	reader := bytes.NewReader(src)
	var err error
	si.Amount, err = readUint64(reader)
	if err != nil {
		return err
	}

	si.OtherAmountThreshold, err = readUint64(reader)
	if err != nil {
		return err
	}

	si.SqrtPriceLimit, err = readUint128(reader)
	if err != nil {
		return err
	}

	si.AmountSpecifiedIsInput, err = readBool(reader)
	if err != nil {
		return err
	}

	si.A2B, err = readBool(reader)
	if err != nil {
		return err
	}

	return nil
}

func (si *OrcaSwapInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction, v2 bool) bool {
	lenAccs := len(tx.Message.AccountKeys)
	var accId int

	if !v2 {
		accId = int(instr.Accounts[2])
		if accId < lenAccs {
			si.WhirlpoolAddress = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[3])
		if accId < lenAccs {
			si.TokenOwnerA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[4])
		if accId < lenAccs {
			si.TokenVaultA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[5])
		if accId < lenAccs {
			si.TokenOwnerB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[6])
		if accId < lenAccs {
			si.TokenVaultB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}
	} else {
		accId = int(instr.Accounts[4])
		if accId < lenAccs {
			si.WhirlpoolAddress = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[5])
		if accId < lenAccs {
			si.TokenMintA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[6])
		if accId < lenAccs {
			si.TokenMintB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[7])
		if accId < lenAccs {
			si.TokenOwnerA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[8])
		if accId < lenAccs {
			si.TokenVaultA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[9])
		if accId < lenAccs {
			si.TokenOwnerB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[10])
		if accId < lenAccs {
			si.TokenVaultB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}
	}

	return true
}

type OrcaTwoHopSwapInstruction struct {
	// Context
	WhirlpoolA solana.PublicKey
	WhirlpoolB solana.PublicKey

	// > V2
	TokenMintInput        solana.PublicKey
	TokenMintIntermediate solana.PublicKey
	TokenMintOutput       solana.PublicKey

	TokenOwnerInput           solana.PublicKey
	TokenVaultOneInput        solana.PublicKey
	TokenVaultOneIntermediate solana.PublicKey
	TokenVaultTwoIntermediate solana.PublicKey
	TokenVaultTwoOutput       solana.PublicKey
	TokenOwnerOutput          solana.PublicKey
	// < V2

	TokenOwnerOneA solana.PublicKey
	TokenVaultOneA solana.PublicKey

	TokenOwnerOneB solana.PublicKey
	TokenVaultOneB solana.PublicKey

	TokenOwnerTwoA solana.PublicKey
	TokenVaultTwoA solana.PublicKey

	TokenOwnerTwoB solana.PublicKey
	TokenVaultTwoB solana.PublicKey

	// Data
	Amount               uint64
	OtherAmountThreshold uint64
	AmountSpecifiedInput bool
	A2BOne               bool
	A2BTwo               bool
	SqrtPriceOne         *bin.Uint128
	SqrtPriceTwo         *bin.Uint128
}

func (si *OrcaTwoHopSwapInstruction) Unpack(src []byte) error {
	reader := bytes.NewReader(src)
	var err error
	si.Amount, err = readUint64(reader)
	if err != nil {
		return err
	}

	si.OtherAmountThreshold, err = readUint64(reader)
	if err != nil {
		return err
	}

	si.AmountSpecifiedInput, err = readBool(reader)
	if err != nil {
		return err
	}

	si.A2BOne, err = readBool(reader)
	if err != nil {
		return err
	}

	si.A2BTwo, err = readBool(reader)
	if err != nil {
		return err
	}

	si.SqrtPriceOne, err = readUint128(reader)
	if err != nil {
		return err
	}

	si.SqrtPriceTwo, err = readUint128(reader)
	if err != nil {
		return err
	}

	return nil
}

func (si *OrcaTwoHopSwapInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction, v2 bool) bool {
	lenAccs := len(tx.Message.AccountKeys)
	var accId int

	if v2 {
		accId = int(instr.Accounts[0])
		if accId < lenAccs {
			si.WhirlpoolA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[1])
		if accId < lenAccs {
			si.WhirlpoolB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[2])
		if accId < lenAccs {
			si.TokenMintInput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[3])
		if accId < lenAccs {
			si.TokenMintIntermediate = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[4])
		if accId < lenAccs {
			si.TokenMintOutput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[8])
		if accId < lenAccs {
			si.TokenOwnerInput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[9])
		if accId < lenAccs {
			si.TokenVaultOneInput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[10])
		if accId < lenAccs {
			si.TokenVaultOneIntermediate = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[11])
		if accId < lenAccs {
			si.TokenVaultTwoIntermediate = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[12])
		if accId < lenAccs {
			si.TokenVaultTwoOutput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[13])
		if accId < lenAccs {
			si.TokenOwnerOutput = tx.Message.AccountKeys[accId]
		} else {
			return false
		}
	} else {
		accId = int(instr.Accounts[2])
		if accId < lenAccs {
			si.WhirlpoolA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[3])
		if accId < lenAccs {
			si.WhirlpoolB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[4])
		if accId < lenAccs {
			si.TokenOwnerOneA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[5])
		if accId < lenAccs {
			si.TokenVaultOneA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[6])
		if accId < lenAccs {
			si.TokenOwnerOneB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[7])
		if accId < lenAccs {
			si.TokenVaultOneB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[8])
		if accId < lenAccs {
			si.TokenOwnerTwoA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[9])
		if accId < lenAccs {
			si.TokenVaultTwoA = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[10])
		if accId < lenAccs {
			si.TokenOwnerTwoB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}

		accId = int(instr.Accounts[11])
		if accId < lenAccs {
			si.TokenVaultTwoB = tx.Message.AccountKeys[accId]
		} else {
			return false
		}
	}

	return true
}

func ParseOrcaSwapEvents(logs []string) []OrcaLog {
	events := []OrcaLog{}
	swapCount := 0
	orcaInstr := 0
	twoHopCount := 0
	for i := range logs {
		idx := strings.Index(logs[i], OrcaWhirlPoolAddress.String())
		if idx != -1 {
			orcaInstr++
			continue
		}
		idx = strings.Index(logs[i], "TwoHopSwap")
		if orcaInstr > 0 && idx != -1 {
			twoHopCount += 2
			continue
		}

		idx = strings.Index(logs[i], "Swap")
		if orcaInstr > 0 && idx != -1 {
			swapCount++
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

		se := TradeEvent{}
		if err := se.Unpack(rawBody); err != nil {
			continue
		}

		if orcaInstr > 0 {
			if swapCount > 0 {
				events = append(events, OrcaLog{
					Type:  OrcaInstructionType(SwapInstructionDiscriminator),
					Event: se,
				})
				swapCount--
				orcaInstr--
			}
			if twoHopCount > 0 {
				events = append(events, OrcaLog{
					Type:  OrcaInstructionType(TwoHopSwapInstructionDiscriminator),
					Event: se,
				})
				twoHopCount--
				if twoHopCount == 0 {
					orcaInstr--
				}
			}
		}
	}

	return events
}
