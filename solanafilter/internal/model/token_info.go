package model

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

var (
	TokenProgram         = solana.MustPublicKeyFromBase58("TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA")
	Token22Program       = solana.MustPublicKeyFromBase58("TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb")
	ComputeBudgetProgram = solana.MustPublicKeyFromBase58("ComputeBudget111111111111111111111111111111")
	ATokenProgram        = solana.MustPublicKeyFromBase58("ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL")
	SystemProgram        = solana.MustPublicKeyFromBase58("11111111111111111111111111111111")

	SolanaToken = solana.MustPublicKeyFromBase58("So11111111111111111111111111111111111111112")
)

type TokenAccsInfo struct {
	Owners map[solana.PublicKey]solana.PublicKey
	Mints  map[solana.PublicKey]solana.PublicKey
}

func NewTokenAccsInfo() *TokenAccsInfo {
	return &TokenAccsInfo{
		Owners: make(map[solana.PublicKey]solana.PublicKey),
		Mints:  make(map[solana.PublicKey]solana.PublicKey),
	}
}

func (t *TokenAccsInfo) Update(
	ctx context.Context,
	cli *osolana.SolanaClient,
	tx *Tx,
	instrIdx int,
	accs map[solana.PublicKey]osolana.Unpacker,
	callMethods bool,
) error {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic while updating token acc", "err", r, "txHash", tx.Transaction.Signatures[0])
		}
	}()
	instr := tx.Transaction.Message.Instructions[instrIdx]
	programID := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
	if !programID.IsAnyOf(
		Token22Program,
		TokenProgram,
		ATokenProgram,
	) {
		return nil
	}

	// if associated token account program is called
	// it means that further checks of its child instructions are not necessary
	if parentIdx, ok := tx.InstructionParents[instrIdx]; ok {
		parentInstr := tx.Transaction.Message.Instructions[parentIdx]
		parentProgramID := tx.Transaction.Message.AccountKeys[parentInstr.ProgramIDIndex]
		if ATokenProgram.Equals(parentProgramID) {
			return nil
		}
	}

	if ATokenProgram.Equals(programID) {
		atai := osolana.AssociatedTokenAccountInstruction{}
		if val, ok := tx.InstructionParsed[instrIdx]; ok {
			if err := json.Unmarshal(val, &atai); err != nil {
				return err
			}
		} else {
			if err := atai.Unpack(instr.Data); err != nil {
				return err
			}

			if err := atai.ParseAccounts(tx.Transaction, &instr); err != nil {
				return err
			}
		}

		if !atai.Wallet.IsZero() {
			t.Owners[atai.TokenAcc] = atai.Wallet
		} else {
			t.Owners[atai.TokenAcc] = atai.Funder
		}
		if !atai.Mint.IsZero() {
			t.Mints[atai.TokenAcc] = atai.Mint
		}

		return nil
	}

	tpi := osolana.TokenProgramInstruction{}

	if val, ok := tx.InstructionParsed[instrIdx]; ok {
		if err := json.Unmarshal(val, &tpi); err != nil {
			return err
		}
	} else {
		if err := tpi.Unpack(instr.Data); err != nil {
			return err
		}

		if err := tpi.ParseAccs(tx.Transaction, &instr); err != nil {
			return err
		}
	}

	switch tpi.Tag {
	case osolana.InitAccount, osolana.InitAccount2, osolana.InitAccount3:
		t.Owners[tpi.Sender] = tpi.Owner
		t.Mints[tpi.Sender] = tpi.Mint
	case osolana.CloseAccountTag:
		t.Owners[tpi.Sender] = tpi.Owner
	case osolana.TransferCheckedTag, osolana.TransferFeeExtension:
		if !tpi.IsTransfer() {
			return nil
		}

		t.Owners[tpi.Sender] = tpi.Owner
		t.Mints[tpi.Sender] = tpi.Mint
		t.Mints[tpi.Receiver] = tpi.Mint
	}

	switch tpi.Tag {
	case osolana.TransferTag:
		t.Owners[tpi.Sender] = tpi.Owner

		if mint, ok := t.Mints[tpi.Sender]; !ok {
			if mint, ok := t.Mints[tpi.Receiver]; !ok {
				if !callMethods {
					accs[tpi.Sender] = &osolana.TokenAccountData{}
					accs[tpi.Receiver] = &osolana.TokenAccountData{}
					return nil
				}

				// var senderAcc *osolana.TokenAccountData

				// acc, ok := accs[tpi.Sender]
				// if ok {
				// 	senderAcc = acc.(*osolana.TokenAccountData)

				// 	if senderAcc.Owner.IsZero() {
				// 		acc, ok := accs[tpi.Receiver]
				// 		if ok {
				// 			receiverAcc := acc.(*osolana.TokenAccountData)
				// 			if receiverAcc.Owner.IsZero() {
				// 				slog.Error("token accounts not found", "accounts", []string{tpi.Sender.String(), tpi.Receiver.String()})
				// 				return fmt.Errorf("token accounts not found")
				// 			}
				// 			t.Mints[tpi.Sender] = receiverAcc.Mint
				// 			t.Mints[tpi.Receiver] = receiverAcc.Mint
				// 			slog.Error("sender token account not found", "account", tpi.Sender.String())
				// 		}
				// 	} else {
				// 		t.Mints[tpi.Sender] = senderAcc.Mint
				// 		t.Mints[tpi.Receiver] = senderAcc.Mint
				// 	}
				// }

				senderAcc, err := cli.GetTokenAccount(ctx, tpi.Sender)
				if err != nil {
					return err
				} else if senderAcc == nil {
					receiverAcc, err := cli.GetTokenAccount(ctx, tpi.Receiver)
					if err != nil {
						return err
					} else {
						if receiverAcc == nil {
							slog.Warn("token accounts not found", "accounts", []string{tpi.Sender.String(), tpi.Receiver.String()})
							return fmt.Errorf("token accounts not found / invalid")
						}
						t.Mints[tpi.Sender] = receiverAcc.Mint
						t.Mints[tpi.Receiver] = receiverAcc.Mint
						slog.Warn("sender token account not found", "account", tpi.Sender.String())
					}
				} else {
					t.Mints[tpi.Sender] = senderAcc.Mint
					t.Mints[tpi.Receiver] = senderAcc.Mint
				}
			} else {
				t.Mints[tpi.Sender] = mint
			}
		} else {
			t.Mints[tpi.Receiver] = mint
		}
	}

	switch tpi.Tag {
	case osolana.TransferTag, osolana.TransferCheckedTag, osolana.TransferFeeExtension:
		if !tpi.IsTransfer() {
			return nil
		}

		if _, ok := t.Owners[tpi.Receiver]; !ok {
			if !callMethods {
				accs[tpi.Receiver] = &osolana.TokenAccountData{}
				return nil
			}
			if acc, ok := accs[tpi.Receiver]; ok {
				ta := acc.(*osolana.TokenAccountData)
				t.Owners[tpi.Receiver] = ta.Owner
				return nil
			}
			receiverAcc, err := cli.GetTokenAccount(ctx, tpi.Receiver)
			if err != nil {
				return err
			}
			if receiverAcc == nil {
				// TODO inspect such behaviour
				slog.Error("receiver token account is not found", "account", tpi.Receiver)
				t.Owners[tpi.Receiver] = tpi.Receiver
				return nil
			}

			t.Owners[tpi.Receiver] = receiverAcc.Owner
		}
	}

	return nil
}
