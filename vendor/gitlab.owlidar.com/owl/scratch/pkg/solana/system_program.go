package solana

import (
	"log"

	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
)

type SystemInstructionTypes string

const (
	SystemTransfer              SystemInstructionTypes = "transfer"
	SystemAllocate              SystemInstructionTypes = "allocate"
	SystemAssign                SystemInstructionTypes = "assign"
	SystemCreateAccount         SystemInstructionTypes = "createAccount"
	SystemCreateAccountWithSeed SystemInstructionTypes = "createAccountWithSeed"
)

type SystemTransferInstruction struct {
	Destination solana.PublicKey
	Lamports    uint64
	Source      solana.PublicKey
}

type SystemAllocateInstruction struct {
	Account solana.PublicKey
	Space   uint64
}

type SystemAssignInstruction struct {
	Owner   solana.PublicKey
	Account solana.PublicKey
}

type SystemCreateAccountInstruction struct {
	Owner   solana.PublicKey
	Account solana.PublicKey
	Source  solana.PublicKey
}

type SystemCreateAccountWithSeedInstruction struct {
	Base    solana.PublicKey
	Seed    string
	Owner   solana.PublicKey
	Account solana.PublicKey
	Source  solana.PublicKey
}

type SystemInstruction struct {
	Type SystemInstructionTypes

	Transfer              *SystemTransferInstruction
	Allocate              *SystemAllocateInstruction
	Assign                *SystemAssignInstruction
	CreateAccount         *SystemCreateAccountInstruction
	CreateAccountWithSeed *SystemCreateAccountWithSeedInstruction
}

func (si *SystemInstruction) UnmarshalJSON(src []byte) error {
	rj := RawJSON{}

	if err := json.Unmarshal(src, &rj); err != nil {
		return err
	}

	si.Type = SystemInstructionTypes(rj.InstructionType)

	switch si.Type {
	case SystemTransfer:
		si.Transfer = &SystemTransferInstruction{
			Destination: solana.MustPublicKeyFromBase58(rj.Info["destination"].(string)),
			Lamports:    uint64(rj.Info["lamports"].(float64)),
			Source:      solana.MustPublicKeyFromBase58(rj.Info["source"].(string)),
		}
	case SystemAllocate:
		si.Allocate = &SystemAllocateInstruction{
			Account: solana.MustPublicKeyFromBase58(rj.Info["account"].(string)),
			Space:   uint64(rj.Info["space"].(float64)),
		}
	case SystemAssign:
		si.Assign = &SystemAssignInstruction{
			Account: solana.MustPublicKeyFromBase58(rj.Info["account"].(string)),
			Owner:   solana.MustPublicKeyFromBase58(rj.Info["owner"].(string)),
		}
	case SystemCreateAccount:
		si.CreateAccount = &SystemCreateAccountInstruction{
			Owner:   solana.MustPublicKeyFromBase58(rj.Info["owner"].(string)),
			Source:  solana.MustPublicKeyFromBase58(rj.Info["source"].(string)),
			Account: solana.MustPublicKeyFromBase58(rj.Info["newAccount"].(string)),
		}
	case SystemCreateAccountWithSeed:
		si.CreateAccountWithSeed = &SystemCreateAccountWithSeedInstruction{
			Base:    solana.MustPublicKeyFromBase58(rj.Info["base"].(string)),
			Seed:    rj.Info["seed"].(string),
			Owner:   solana.MustPublicKeyFromBase58(rj.Info["owner"].(string)),
			Source:  solana.MustPublicKeyFromBase58(rj.Info["source"].(string)),
			Account: solana.MustPublicKeyFromBase58(rj.Info["newAccount"].(string)),
		}
	default:
		log.Println("WARN unknown type of system instruction", "type", si.Type, "body", string(src))
	}

	return nil
}
