package model

import (
	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type Tx struct {
	Slot                   uint64
	Transaction            *solana.Transaction
	InnerInstructions      []rpc.InnerInstruction
	InstructionParents     map[int]int
	InstructionParsed      map[int][]byte
	InnerInstructionParsed map[int]map[int][]byte
	LogMessages            []string
}

type ParsedTx struct {
	Slot        uint64
	Transaction *rpc.ParsedTransaction
	Meta        *rpc.ParsedTransactionMeta
}

func (tx *Tx) FlatInstructions() {
	if tx.InstructionParents != nil {
		return
	}
	tx.InstructionParents = make(map[int]int)
	res := make([]solana.CompiledInstruction, 0, len(tx.Transaction.Message.Instructions))

	innerInstrs := make(map[uint16][]solana.CompiledInstruction, len(tx.InnerInstructions))

	for _, inner := range tx.InnerInstructions {
		innerInstrs[inner.Index] = inner.Instructions
	}

	newParsedInstructions := map[int][]byte{}

	for idx, instr := range tx.Transaction.Message.Instructions {
		res = append(res, instr)

		if val, ok := tx.InstructionParsed[idx]; ok {
			newParsedInstructions[len(res)-1] = val
		}

		inners, ok := innerInstrs[uint16(idx)]
		if ok {
			parentIdx := len(res) - 1
			for i := len(res); i < len(res)+len(inners); i++ {
				tx.InstructionParents[i] = parentIdx
			}

			for i := range inners {
				res = append(res, inners[i])
				if inParsed := tx.InnerInstructionParsed[idx]; inParsed != nil {
					if val, ok := inParsed[i]; ok {
						newParsedInstructions[len(res)-1] = val
					}
				}
			}
		}

	}

	tx.InstructionParsed = newParsedInstructions
	tx.Transaction.Message.Instructions = res
}

func readParsedInstruction(envelope *rpc.InstructionInfoEnvelope) ([]byte, bool) {
	if envelope == nil {
		return nil, false
	}
	body, err := envelope.MarshalJSON()
	if err != nil {
		return nil, false
	}

	type Info struct {
		Type string `json:"type"`
	}

	ti := Info{}

	if len(body) == 0 || (len(body) == 4 && string(body) == "null") {
		return nil, false
	}

	err = json.Unmarshal(body, &ti)

	return body, ti.Type != "" || err == nil
}

func (tx *ParsedTx) ToTx() *Tx {
	accs := solana.PublicKeySlice{}
	accsMap := map[solana.PublicKey]int{}
	for _, acc := range tx.Transaction.Message.AccountKeys {
		accs = append(accs, acc.PublicKey)
		accsMap[acc.PublicKey] = len(accs) - 1
	}

	instructionParsed := map[int][]byte{}
	innerInstructionParsed := map[int]map[int][]byte{}

	instrs := make([]solana.CompiledInstruction, 0, len(tx.Transaction.Message.Instructions))

	for _, instr := range tx.Transaction.Message.Instructions {
		jsonBody, ok := readParsedInstruction(instr.Parsed)
		if !ok {
			instrAccs := make([]uint16, 0, len(instr.Accounts))

			for _, acc := range instr.Accounts {
				instrAccs = append(instrAccs, uint16(accsMap[acc]))
			}
			instrs = append(instrs, solana.CompiledInstruction{
				ProgramIDIndex: uint16(accsMap[instr.ProgramId]),
				Accounts:       instrAccs,
				Data:           instr.Data,
			})
		} else {
			instrs = append(instrs, solana.CompiledInstruction{
				ProgramIDIndex: uint16(accsMap[instr.ProgramId]),
			})
			instructionParsed[len(instrs)-1] = jsonBody
		}
	}

	ttx := solana.Transaction{
		Signatures: tx.Transaction.Signatures,
		Message: solana.Message{
			AccountKeys:     accs,
			Instructions:    instrs,
			RecentBlockhash: solana.MustHashFromBase58(tx.Transaction.Message.RecentBlockHash),
		},
	}

	innerInstrs := make([]rpc.InnerInstruction, 0, len(tx.Meta.InnerInstructions))

	for _, instr := range tx.Meta.InnerInstructions {
		inInstrs := make([]solana.CompiledInstruction, 0, len(instr.Instructions))
		for _, inInstr := range instr.Instructions {
			jsonBody, ok := readParsedInstruction(inInstr.Parsed)
			if !ok {
				instrAccs := make([]uint16, 0, len(inInstr.Accounts))

				for _, acc := range inInstr.Accounts {
					instrAccs = append(instrAccs, uint16(accsMap[acc]))
				}
				inInstrs = append(inInstrs, solana.CompiledInstruction{
					ProgramIDIndex: uint16(accsMap[inInstr.ProgramId]),
					Accounts:       instrAccs,
					Data:           inInstr.Data,
				})
			} else {
				inInstrs = append(inInstrs, solana.CompiledInstruction{
					ProgramIDIndex: uint16(accsMap[inInstr.ProgramId]),
				})
				if innerInstructionParsed[int(instr.Index)] == nil {
					innerInstructionParsed[int(instr.Index)] = make(map[int][]byte)
				}
				innerInstructionParsed[int(instr.Index)][len(inInstrs)-1] = jsonBody
			}
		}

		innerInstrs = append(innerInstrs, rpc.InnerInstruction{
			Index:        uint16(instr.Index),
			Instructions: inInstrs,
		})
	}

	return &Tx{
		Slot:                   tx.Slot,
		Transaction:            &ttx,
		InnerInstructions:      innerInstrs,
		InstructionParsed:      instructionParsed,
		InnerInstructionParsed: innerInstructionParsed,
		LogMessages:            tx.Meta.LogMessages,
	}
}
