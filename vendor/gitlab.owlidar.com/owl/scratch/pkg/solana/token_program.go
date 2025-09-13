package solana

import (
	"bytes"
	"encoding/binary"
	"log"
	"strconv"

	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
)

const InitAccount uint8 = 1
const InitAccount2 uint8 = 16
const InitAccount3 uint8 = 18

const TransferTag uint8 = 3
const CloseAccountTag uint8 = 9
const TransferCheckedTag uint8 = 12
const TransferFeeExtension uint8 = 26

const TransferFeeExtensionEnumTransfer = 1

type TokenProgramInstruction struct {
	Tag          uint8
	ExtensionTag uint8

	Decimals uint8
	Fee      uint64
	Amount   uint64

	Owner    solana.PublicKey
	OwnerIdx int

	Sender       solana.PublicKey
	SenderAccIdx int

	Mint    solana.PublicKey
	MintIdx int

	Receiver    solana.PublicKey
	ReceiverIdx int
}

func (tf *TokenProgramInstruction) Unpack(src []byte) error {
	var u8 uint8
	var u64 uint64

	reader := bytes.NewReader(src)

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return err
	}

	tf.Tag = u8

	if tf.Tag == InitAccount2 || tf.Tag == InitAccount3 {
		pubKey := [32]byte{}

		n, err := reader.Read(pubKey[:])
		if err != nil {
			return err
		}
		if n != len(pubKey) {
			return ErrInvalidAddress
		}
		tf.Owner = pubKey
		return nil
	}

	if tf.Tag == TransferFeeExtension {
		if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
			return err
		}

		tf.ExtensionTag = u8
	}

	if !tf.IsTransfer() {
		return nil
	}

	if err := binary.Read(reader, binary.LittleEndian, &u64); err != nil {
		return err
	}

	tf.Amount = u64

	if tf.Tag == TransferCheckedTag || tf.Tag == TransferFeeExtension {
		if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
			return err
		}
		tf.Decimals = u8
	}

	if tf.ExtensionTag == TransferFeeExtensionEnumTransfer {
		if err := binary.Read(reader, binary.LittleEndian, &u64); err != nil {
			return err
		}
		tf.Fee = u64
	}

	return nil
}

func (tf TokenProgramInstruction) IsTransfer() bool {
	return tf.Tag == TransferCheckedTag ||
		tf.Tag == TransferTag ||
		(tf.Tag == TransferFeeExtension &&
			tf.ExtensionTag == TransferFeeExtensionEnumTransfer)
}

func (tf *TokenProgramInstruction) ParseAccs(tx *solana.Transaction, instr *solana.CompiledInstruction) error {
	lenAccs := len(tx.Message.AccountKeys)

	tf.SenderAccIdx = int(instr.Accounts[0])
	if tf.SenderAccIdx < lenAccs {
		tf.Sender = tx.Message.AccountKeys[tf.SenderAccIdx]
	}

	switch tf.Tag {
	case InitAccount, InitAccount2, InitAccount3, TransferCheckedTag, TransferFeeExtension:
		tf.MintIdx = int(instr.Accounts[1])
		if tf.MintIdx < lenAccs {
			tf.Mint = tx.Message.AccountKeys[tf.MintIdx]
		}
	}

	switch tf.Tag {
	case InitAccount, CloseAccountTag:
		tf.OwnerIdx = int(instr.Accounts[2])
		if tf.OwnerIdx < lenAccs {
			tf.Owner = tx.Message.AccountKeys[tf.OwnerIdx]
		}
	case TransferTag:
		tf.ReceiverIdx = int(instr.Accounts[1])
		if tf.ReceiverIdx < lenAccs {
			tf.Receiver = tx.Message.AccountKeys[tf.ReceiverIdx]
		}
		tf.OwnerIdx = int(instr.Accounts[2])
		if tf.OwnerIdx < lenAccs {
			tf.Owner = tx.Message.AccountKeys[tf.OwnerIdx]
		}
	case TransferCheckedTag, TransferFeeExtension:
		if !tf.IsTransfer() {
			return nil
		}
		tf.ReceiverIdx = int(instr.Accounts[2])
		if tf.ReceiverIdx < lenAccs {
			tf.Receiver = tx.Message.AccountKeys[tf.ReceiverIdx]
		}
		tf.OwnerIdx = int(instr.Accounts[3])
		if tf.OwnerIdx < lenAccs {
			tf.Owner = tx.Message.AccountKeys[tf.OwnerIdx]
		}
	}

	return nil
}

type RawJSON struct {
	Info            map[string]interface{} `json:"info"`
	InstructionType string                 `json:"type"`
}

func (tf *TokenProgramInstruction) UnmarshalJSON(src []byte) error {
	rj := RawJSON{}

	if err := json.Unmarshal(src, &rj); err != nil {
		return err
	}

	switch rj.InstructionType {
	case "transfer":
		tf.Tag = TransferTag
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["source"].(string))
		tf.Receiver = solana.MustPublicKeyFromBase58(rj.Info["destination"].(string))
		if _, ok := rj.Info["multisigAuthority"]; ok {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["multisigAuthority"].(string))
		} else {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["authority"].(string))
		}

		var err error
		tf.Amount, err = strconv.ParseUint(rj.Info["amount"].(string), 10, 64)
		if err != nil {
			return err
		}
	case "transferChecked":
		tf.Tag = TransferCheckedTag
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["source"].(string))
		tf.Receiver = solana.MustPublicKeyFromBase58(rj.Info["destination"].(string))
		tf.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		if _, ok := rj.Info["multisigAuthority"]; ok {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["multisigAuthority"].(string))
		} else {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["authority"].(string))
		}

		tokenAmount := rj.Info["tokenAmount"].(map[string]interface{})
		var err error
		tf.Amount, err = strconv.ParseUint(tokenAmount["amount"].(string), 10, 64)
		if err != nil {
			return err
		}
		tf.Decimals = uint8(tokenAmount["decimals"].(float64))
	case "closeAccount":
		tf.Tag = CloseAccountTag
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
		if _, ok := rj.Info["multisigOwner"]; ok {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["multisigOwner"].(string))
		} else {
			tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["owner"].(string))
		}
		tf.Receiver = solana.MustPublicKeyFromBase58(rj.Info["destination"].(string))
	case "initializeAccount":
		tf.Tag = InitAccount
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
		tf.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["owner"].(string))

	case "initializeAccount2":
		tf.Tag = InitAccount2
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
		tf.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["owner"].(string))

	case "initializeAccount3":
		tf.Tag = InitAccount3
		tf.Sender = solana.MustPublicKeyFromBase58(rj.Info["account"].(string))
		tf.Mint = solana.MustPublicKeyFromBase58(rj.Info["mint"].(string))
		tf.Owner = solana.MustPublicKeyFromBase58(rj.Info["owner"].(string))
	case "initializeImmutableOwner", "getAccountDataSize", "syncNative", "mintTo", "mintToChecked", "burn", "burnChecked", "setAuthority", "approve", "approveChecked", "revoke":
		// TODO: implement this

	default:
		log.Println("WARN unknown type of token instruction", rj.InstructionType)
	}

	return nil
}
