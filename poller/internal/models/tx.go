package models

import (
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type Signature struct {
	Sig  string
	Slot uint64
}

type Tx struct {
	Slot                   uint64
	Transaction            *solana.Transaction
	InnerInstructions      []rpc.InnerInstruction
	InstructionParents     map[int]int
	InnerInstructionParsed map[int]map[int][]byte
	LogMessages            []string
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

	tx.Transaction.Message.Instructions = res
}
