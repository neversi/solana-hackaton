package solanafilter

import (
	"context"
	"math/big"

	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

var (
	TokenProgram         = solana.MustPublicKeyFromBase58("TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA")
	Token22Program       = solana.MustPublicKeyFromBase58("TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb")
	ComputeBudgetProgram = solana.MustPublicKeyFromBase58("ComputeBudget111111111111111111111111111111")
	ATokenProgram        = solana.MustPublicKeyFromBase58("ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL")
)

var onlyTokenTransferPrograms = solana.PublicKeySlice{Token22Program, TokenProgram}
var generalWithTokenTransferPrograms = solana.PublicKeySlice{Token22Program, TokenProgram, ATokenProgram, ComputeBudgetProgram, solana.SystemProgramID}

func isOnlyTokenTransfer(tx *model.Tx) bool {
	for _, instr := range tx.Transaction.Message.Instructions {
		program := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
		if !generalWithTokenTransferPrograms.Contains(program) {
			return false
		}
	}

	return true
}

func hasTokenTransfers(tx *model.Tx) bool {
	for _, instr := range tx.Transaction.Message.Instructions {
		program := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
		if onlyTokenTransferPrograms.Contains(program) {
			return true
		}
	}

	return false
}

var swapPrograms = map[solana.PublicKey]struct{}{
	// Jupiter
	solana.MustPublicKeyFromBase58("JUP6LkbZbjS1jKKwapdHNy74zcZ3tLUZoi5QNyVTaV4"): {},
	solana.MustPublicKeyFromBase58("JUP4Fb2cqiRUcaTHdrPC8h2gNsA2ETXiPDD33WcGuJB"): {},
	solana.MustPublicKeyFromBase58("swapNyd8XiQwJ6ianp9snpu4brUqFxadzvHebnAXjJZ"): {},

	// Lifinity
	solana.MustPublicKeyFromBase58("2wT8Yq49kHgDzXuPxZSaeLaH1qbmGXtEyPy64bL7aD3c"): {},

	// Raydium
	solana.MustPublicKeyFromBase58("CAMMCzo5YL8w4VFF8KVHrK22GGUsp5VTaW7grrKgrWqK"): {},
	solana.MustPublicKeyFromBase58("CPMMoo8L3F4NbTegBCKVNunggL7H1ZpdTHKxQB5qKP1C"): {},
	solana.MustPublicKeyFromBase58("675kPX9MHTjS2zt1qfr1NYHuzeLXfQM9H24wFSUt1Mp8"): {},
	solana.MustPublicKeyFromBase58("5quBtoiQqxF9Jv6KYKctB59NT3gtJD2Y65kdnB1Uev3h"): {},
	solana.MustPublicKeyFromBase58("27haf8L6oxUeXrHrgEgsexjSY5hbVUWEmvv9Nyxg8vQv"): {},
	solana.MustPublicKeyFromBase58("RVKd61ztZW9GUwhRbbLoYVRE5Xf1B2tVscKqwZqXgEr"):  {},
	solana.MustPublicKeyFromBase58("routeUGWgWzqBWFcrCfv8tritsqukccJPu3q5GPP3xS"):  {},

	// Orca
	solana.MustPublicKeyFromBase58("whirLbMiicVdio4qvUfM5KAg6Ct8VwpYzGff3uctyCc"):  {},
	solana.MustPublicKeyFromBase58("9W959DqEETiGZocYWCQPaJ6sBmUzgfxXfqGeTEdp3aQP"): {},
	solana.MustPublicKeyFromBase58("DjVE6JNiYqPL2QXyCUUh8rNjHrbz9hXHNYt99MQ59qw1"): {},

	// Meteora
	solana.MustPublicKeyFromBase58("LBUZKhRxPF3XUpBCjp4YzTKgLccjZhTSDM9YuVaPwxo"):  {},
	solana.MustPublicKeyFromBase58("Eo7WjKq67rjJQSZxS6z3YkapzY3eMj6Xy8X5EQVn5UaB"): {},

	// Phoenix
	solana.MustPublicKeyFromBase58("PhoeNiXZ8ByJGLkxNfZRnkUfjvmuYqLR89jjFHGqdXY"): {},

	// PumpFun added
	// AMM
	solana.MustPublicKeyFromBase58("pAMMBay6oceH9fJKBRHGP5D4bD4sWpmSwMn52FMfXEA"): {},
	// PF
	solana.MustPublicKeyFromBase58("6EF8rrecthR5Dkzon8Nwu78hRvfCKubJ14M5uBEwF6P"): {},

	// Boop.Fun
	solana.MustPublicKeyFromBase58("boop8hVGQGqehUK2iVEMEnMrL5RbjywRzHKBmBE7ry4"): {},
}

func isSwapTx(tx *model.Tx) bool {
	for _, instr := range tx.Transaction.Message.Instructions {
		programIdx := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
		if _, ok := swapPrograms[programIdx]; ok {
			return true
		}
	}

	return false
}

// 2 Requests per transfer
func getAllTransfers(ctx context.Context, ocli *osolana.SolanaClient, tx *model.Tx, tokenAccsInfo *model.TokenAccsInfo) (map[int]model.TokenTransfer, error) {
	accs := map[solana.PublicKey]osolana.Unpacker{}
	for instrIdx := range tx.Transaction.Message.Instructions {
		if err := tokenAccsInfo.Update(ctx, ocli, tx, instrIdx, accs, false); err != nil {
			return nil, err
		}
	}

	maccs := map[solana.PublicKey][]osolana.Unpacker{}
	for acc, u := range accs {
		maccs[acc] = append(maccs[acc], u)
	}
	err := ocli.GetMultipleAccountsData(ctx, maccs, &rpc.GetMultipleAccountsOpts{
		Encoding:   solana.EncodingBase64,
		Commitment: rpc.CommitmentConfirmed,
	})
	if err != nil {
		return nil, err
	}

	for instrIdx := range tx.Transaction.Message.Instructions {
		if err := tokenAccsInfo.Update(ctx, ocli, tx, instrIdx, accs, true); err != nil {
			return nil, err
		}
	}

	mintsAcc := make(map[solana.PublicKey][]osolana.Unpacker)

	for idx, instr := range tx.Transaction.Message.Instructions {
		_ = idx
		programID := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
		if !programID.IsAnyOf(Token22Program, TokenProgram) {
			continue
		}
		tpi := osolana.TokenProgramInstruction{}

		if val, ok := tx.InstructionParsed[idx]; ok {
			if err := json.Unmarshal(val, &tpi); err != nil {
				return nil, err
			}
		} else {
			err := tpi.Unpack(instr.Data)
			if err != nil {
				return nil, err
			}

			if !tpi.IsTransfer() {
				continue
			}

			if err := tpi.ParseAccs(tx.Transaction, &instr); err != nil {
				return nil, err
			}
		}

		if tpi.Tag == osolana.TransferTag {
			mintsAcc[tokenAccsInfo.Mints[tpi.Sender]] = append(mintsAcc[tokenAccsInfo.Mints[tpi.Sender]], &osolana.MintAccountData{})
		}

		mintMetaAcc, err := ocli.GetTokenMetadataPDA(ctx, tokenAccsInfo.Mints[tpi.Sender])
		if err != nil {
			return nil, err
		}

		mintsAcc[mintMetaAcc] = append(mintsAcc[mintMetaAcc], &osolana.Metadata{})
	}

	err = ocli.GetMultipleAccountsData(ctx, mintsAcc, &rpc.GetMultipleAccountsOpts{
		Encoding:   solana.EncodingBase64,
		Commitment: rpc.CommitmentConfirmed,
	})
	if err != nil {
		return nil, err
	}

	transfers := map[int]model.TokenTransfer{}

	for instrIdx, instr := range tx.Transaction.Message.Instructions {
		programID := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
		if !programID.IsAnyOf(Token22Program, TokenProgram) {
			continue
		}

		tpi := osolana.TokenProgramInstruction{}

		err := tpi.Unpack(instr.Data)
		if err != nil {
			return nil, err
		}

		if !tpi.IsTransfer() {
			continue
		}

		if err := tpi.ParseAccs(tx.Transaction, &instr); err != nil {
			return nil, err
		}

		var receiverOwner solana.PublicKey
		var decimal uint8

		receiverOwner = tokenAccsInfo.Owners[tpi.Receiver]

		if tpi.Tag == osolana.TransferTag {
			var mintAcc *osolana.MintAccountData
			accs, ok := mintsAcc[tokenAccsInfo.Mints[tpi.Sender]]
			if !ok {
				mintAcc, err = ocli.GetMintAccount(ctx, tokenAccsInfo.Mints[tpi.Sender])
				if err != nil {
					return nil, err
				}
			} else {
				mintAcc = accs[0].(*osolana.MintAccountData)
			}

			decimal = mintAcc.Decimals
		} else {
			decimal = tpi.Decimals
		}

		var mintMeta *osolana.Metadata
		mintMetaAcc, err := ocli.GetTokenMetadataPDA(ctx, tokenAccsInfo.Mints[tpi.Sender])
		if err != nil {
			return nil, err
		}

		accs, ok := mintsAcc[mintMetaAcc]
		if ok {
			mintMeta = accs[0].(*osolana.Metadata)
		} else {
			mintMeta, err = ocli.GetTokenMetadata(ctx, tokenAccsInfo.Mints[tpi.Sender])
			if err != nil {
				return nil, err
			}
		}

		transfer := model.TokenTransfer{
			Mint:   tokenAccsInfo.Mints[tpi.Sender].String(),
			From:   tpi.Owner.String(),
			To:     receiverOwner.String(),
			Symbol: mintMeta.Symbol,

			Amount:   big.NewInt(int64(tpi.Amount)),
			Decimals: decimal,
		}

		transfers[instrIdx] = transfer
	}

	return transfers, nil
}

func determineFilterType(option types.FilterType) types.FilterType {
	switch option {
	case types.WalletFilter:
		return types.WalletFilter
	case types.DexFilter:
		return types.DexFilter
	case types.CoinFilter:
		return types.CoinFilter
	default:
		return ""
	}
}
