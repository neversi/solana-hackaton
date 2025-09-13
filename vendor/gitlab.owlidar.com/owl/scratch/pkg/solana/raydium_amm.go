package solana

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/gagliardetto/solana-go"
)

var UnsupportedRaydiumInstructions = errors.New("unsupported raydium instruction")
var UnsupportedRaydiumLogs = errors.New("unsupported ray logs")

var RaydiumAMMAddress solana.PublicKey = solana.MustPublicKeyFromBase58("675kPX9MHTjS2zt1qfr1NYHuzeLXfQM9H24wFSUt1Mp8")

// packed
type AmmInfo struct {
	Status AmmStatus

	Nonce uint64

	OrderNum     uint64
	Depth        uint64
	CoinDecimals uint64
	PCDecimals   uint64
	// State          uint64
	// ResetFlag      uint64
	// MinSize        uint64
	// VolMaxCutRatio uint64
	// AmountWave     uint64
	// CoinLotSize    uint64
	// PCLotSize      uint64
	// MinPriceMul    uint64
	// MaxPriceMul    uint64
	// SysDecimal     uint64
	// Fees           struct{8 * uint64} = 64 bytes
	// StateData struct{} 5 * uint64 + 2 * u64 + u64 + 2 * u128 + u64 + 2 * u128 + u64 = 144 bytes

	CoinVault solana.PublicKey
	PCVault   solana.PublicKey

	CoinVaultMint solana.PublicKey
	PCVaultMint   solana.PublicKey
}

type AmmStatus uint64

const (
	Uninitialized AmmStatus = iota
	Initialized
	Disabled
	WithdrawOnly
	LiquidityOnly
	OrderBookOnly
	SwapOnly
	WaitingTrade
)

func (ai *AmmInfo) Unpack(src []byte) error {
	var u64 uint64
	reader := bytes.NewReader(src)
	if err := binary.Read(reader, binary.LittleEndian, &u64); err != nil {
		return err
	}

	ai.Status = AmmStatus(u64)

	if err := binary.Read(reader, binary.LittleEndian, &ai.Nonce); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &ai.OrderNum); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &ai.Depth); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &ai.CoinDecimals); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &ai.PCDecimals); err != nil {
		return err
	}

	// TODO remove if some info is needed
	skipBytes := [10*8 + 8*8 + 144]byte{}

	n, err := reader.Read(skipBytes[:])
	if err != nil {
		return err
	}

	if n != len(skipBytes) {
		return errors.New("Invalid skip bytes")
	}

	n, err = reader.Read(ai.CoinVault[:])
	if err != nil {
		return err
	}
	if n != len(ai.CoinVault) {
		return errors.New("Invalid coin vault address")
	}

	n, err = reader.Read(ai.PCVault[:])
	if err != nil {
		return err
	}
	if n != len(ai.CoinVault) {
		return errors.New("Invalid PC vault address")
	}

	n, err = reader.Read(ai.CoinVaultMint[:])
	if err != nil {
		return err
	}
	if n != len(ai.CoinVault) {
		return errors.New("Invalid coin vault mint address")
	}

	n, err = reader.Read(ai.PCVaultMint[:])
	if err != nil {
		return err
	}
	if n != len(ai.CoinVault) {
		return errors.New("Invalid PC vault mint address")
	}
	// if err := binary.Read(reader, binary.LittleEndian, &ai.State); err != nil {
	// 	return err
	// }

	// TODO parse if needed

	return nil
}

func (ai *AmmInfo) Name() string {
	return "raydium_amm_pool_state"
}

type RaydiumLPInstruction uint8

const (
	Instruction_SwapBaseIn  RaydiumLPInstruction = 9
	Instruction_SwapBaseOut RaydiumLPInstruction = 11
)

type RaydiumAMMInstructionData struct {
	Instruction RaydiumLPInstruction
	SwapIn      *SwapBaseIn
	SwapOut     *SwapBaseOut

	AMMAccount             solana.PublicKey
	UserSourceAccount      solana.PublicKey
	UserDestinationAccount solana.PublicKey
	UserWalletAccount      solana.PublicKey
}

type SwapBaseIn struct {
	AmountIn     uint64
	MinAmountOut uint64
}

type SwapBaseOut struct {
	MaxAmountIn uint64
	AmountOut   uint64
}

func (rd *RaydiumAMMInstructionData) Unpack(src []byte) error {
	var u8 uint8
	var u1_64, u2_64 uint64
	reader := bytes.NewReader(src)

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return err
	}
	rd.Instruction = RaydiumLPInstruction(u8)

	if rd.Instruction != Instruction_SwapBaseIn && rd.Instruction != Instruction_SwapBaseOut {
		return UnsupportedRaydiumInstructions
	}

	if err := binary.Read(reader, binary.LittleEndian, &u1_64); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &u2_64); err != nil {
		return err
	}

	switch rd.Instruction {
	case Instruction_SwapBaseIn:
		rd.SwapIn = &SwapBaseIn{
			AmountIn:     u1_64,
			MinAmountOut: u2_64,
		}
	case Instruction_SwapBaseOut:
		rd.SwapOut = &SwapBaseOut{
			MaxAmountIn: u1_64,
			AmountOut:   u2_64,
		}
	}

	return nil
}

func (tf *RaydiumAMMInstructionData) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) bool {
	if !(tf.Instruction == Instruction_SwapBaseIn ||
		tf.Instruction == Instruction_SwapBaseOut) {
		return false
	}

	lenAccs := len(tx.Message.AccountKeys)

	var accId int

	accId = int(instr.Accounts[1])
	if accId < lenAccs {
		tf.AMMAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	offset := 0

	if len(instr.Accounts) == 18 {
		offset++
	}

	accId = int(instr.Accounts[14+offset])
	if accId < lenAccs {
		tf.UserSourceAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[15+offset])
	if accId < lenAccs {
		tf.UserDestinationAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	accId = int(instr.Accounts[16+offset])
	if accId < lenAccs {
		tf.UserWalletAccount = tx.Message.AccountKeys[accId]
	} else {
		return false
	}

	return true
}

type RayLogType uint8

const (
	SwapBaseInLog  RayLogType = 3
	SwapBaseOutLog RayLogType = 4
)

type AMMDirection uint64

const (
	Coin2PC = 2
	PC2Coin = 1
)

type SwapBaseInLogData struct {
	AmountIn  uint64
	MinOut    uint64
	Direction AMMDirection

	UserSource uint64

	PoolCoin uint64
	PoolPC   uint64

	AmountOut uint64
}

type SwapBaseOutLogData struct {
	MaxIn     uint64
	AmountOut uint64
	Direction uint64

	UserSource uint64

	PoolCoin uint64
	PoolPC   uint64

	DeductIn uint64
}

type RayLog struct {
	Type RayLogType

	SwapBaseIn  *SwapBaseInLogData
	SwapBaseOut *SwapBaseOutLogData
}

func (rl *SwapBaseInLogData) Unpack(reader *bytes.Reader) error {
	if err := binary.Read(reader, binary.LittleEndian, &rl.AmountIn); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.MinOut); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.Direction); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.UserSource); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.PoolCoin); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.PoolPC); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &rl.AmountOut); err != nil {
		return err
	}

	return nil
}

func (rl *SwapBaseOutLogData) Unpack(reader *bytes.Reader) error {
	if err := binary.Read(reader, binary.LittleEndian, &rl.MaxIn); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.AmountOut); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.Direction); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.UserSource); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.PoolCoin); err != nil {
		return err
	}
	if err := binary.Read(reader, binary.LittleEndian, &rl.PoolPC); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &rl.DeductIn); err != nil {
		return err
	}

	return nil
}

func (rl *RayLog) Unpack(src []byte) error {
	var u8 uint8

	reader := bytes.NewReader(src)

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return err
	}

	rl.Type = RayLogType(u8)

	switch rl.Type {
	case SwapBaseInLog:
		sp := SwapBaseInLogData{}
		if err := sp.Unpack(reader); err != nil {
			return err
		}
		rl.SwapBaseIn = &sp
	case SwapBaseOutLog:
		sp := SwapBaseOutLogData{}
		if err := sp.Unpack(reader); err != nil {
			return err
		}
		rl.SwapBaseOut = &sp
	}

	return nil
}

const rayLogStr = "ray_log: "

func ParseRayLog(txLogs []string) ([]RayLog, error) {
	res := []RayLog{}
	for _, txLog := range txLogs {
		idx := strings.Index(txLog, rayLogStr)
		if idx == -1 {
			continue
		}

		txLog = strings.TrimLeft(txLog[idx:], rayLogStr)

		rawBody, err := base64.StdEncoding.DecodeString(txLog)
		if err != nil {
			return nil, err
		}

		rl := RayLog{}

		if err := rl.Unpack(rawBody); err != nil {
			return nil, err
		}

		res = append(res, rl)
	}

	return res, nil
}
