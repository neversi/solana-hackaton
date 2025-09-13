package solanafilter

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"
	"runtime/debug"
	"slices"
	"sort"
	"strings"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/ethereumfilter/pkg/format"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"gitlab.owlidar.com/owl/scratch/pkg/containers"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/exp/maps"
)

type InstructionHandler func(
	ctx context.Context,
	tx *model.Tx,
	instructionIdx int,
	filters map[string]types.FilterID,
	users map[types.FilterID][]types.UserID,
) (*model.Swap, error)

type SwapHandler struct {
	logger *slog.Logger
	*shard.FilterHandler
	ocli *osolana.SolanaClient

	handlers map[string]InstructionHandler
}

func NewSwapHandler(
	logger *slog.Logger,
	ocli *osolana.SolanaClient,
	priceConverter shard.PriceConverter,
) *SwapHandler {
	sh := &SwapHandler{
		logger:        logger,
		FilterHandler: shard.NewFilterHandler("solana-dex-filter", logger, priceConverter),
		ocli:          ocli,
		handlers:      make(map[string]InstructionHandler),
	}

	return sh
}

// func (sh *SwapHandler) Handle(ctx context.Context, tx *model.Tx) ([]any, error) {
// 	filters, users := sh.getRelatedFilters(tx)
// 	if len(filters) == 0 {
// 		return nil, nil
// 	}

// 	if len(users) == 0 {
// 		return nil, nil
// 	}

// 	results := []any{}

// 	for i, instr := range tx.Transaction.Message.Instructions {
// 		handle, ok := sh.handlers[tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].String()]
// 		if ok {
// 			if err := sh.ocli.ProcessTransactionWithAddressLookups(ctx, tx.Transaction); err != nil {
// 				return nil, err
// 			}
// 			swap, err := handle(ctx, tx, i, filters, users)
// 			if err != nil {
// 				return nil, nil
// 			}

// 			filterID := filters[swap.DexAddress.String()]
// 			userIDs := users[filterID]
// 			swap.UserIDs = userIDs
// 			results = append(results, swap)
// 		}
// 	}

// 	return results, nil
// }

// func (sh *SwapHandler) Handler(ctx context.Context, tx *model.Tx) error {

// }

// func (sh *SwapHandler) RaydiumHandler(
// 	ctx context.Context,
// 	tx *model.Tx,
// 	instructionIdx int,
// 	filters map[string]types.FilterID,
// 	users map[types.FilterID][]types.UserID,
// ) (*model.Swap, error) {
// 	instr := tx.Transaction.Message.Instructions[instructionIdx]

// 	rd := osolana.RaydiumInstructionData{}

// 	if err := rd.Unpack(instr.Data); err != nil {
// 		return nil, err
// 	}

// 	rayLogs, err := osolana.ParseRayLog(tx.LogMessages)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if len(rayLogs) == 0 {
// 		return nil, errors.New("ray log not found")
// 	}

// 	ammCoin := tx.Transaction.Message.AccountKeys[instr.Accounts[5]]
// 	ammPc := tx.Transaction.Message.AccountKeys[instr.Accounts[6]]

// 	tokenAccountCoin, err := sh.ocli.GetTokenAccount(ctx, ammCoin)
// 	if err != nil {
// 		return nil, err
// 	}

// 	tokenAccountPc, err := sh.ocli.GetTokenAccount(ctx, ammPc)
// 	if err != nil {
// 		return nil, err
// 	}

// 	mintAccountCoin, err := sh.ocli.GetMintAccount(ctx, tokenAccountCoin.Mint)
// 	if err != nil {
// 		return nil, err
// 	}

// 	mintAccountPc, err := sh.ocli.GetMintAccount(ctx, tokenAccountPc.Mint)
// 	if err != nil {
// 		return nil, err
// 	}

// 	mintMetadataCoin, err := sh.ocli.GetTokenMetadata(ctx, tokenAccountCoin.Mint)
// 	if err != nil {
// 		return nil, err
// 	}

// 	mintMetadataPc, err := sh.ocli.GetTokenMetadata(ctx, tokenAccountPc.Mint)
// 	if err != nil {
// 		return nil, err
// 	}

// 	userAcc := tx.Transaction.Message.AccountKeys[instr.Accounts[17]]

// 	swap := model.Swap{
// 		DexAddress:  tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].String(),
// 		UserAddress: userAcc.String(),

// 		TokenIn:  mintMetadataPc.Symbol,
// 		TokenOut: mintMetadataCoin.Symbol,
// 	}

// 	switch rd.Instruction {
// 	case osolana.Instruction_SwapBaseIn:
// 		swap.AmountIn = float64(rayLogs[0].SwapBaseIn.AmountOut) / Decimals[mintAccountPc.Decimals]
// 		swap.AmountOut = float64(rayLogs[0].SwapBaseIn.AmountIn) / Decimals[mintAccountCoin.Decimals]
// 	case osolana.Instruction_SwapBaseOut:
// 		swap.AmountIn = float64(rayLogs[0].SwapBaseOut.DeductIn) / Decimals[mintAccountPc.Decimals]
// 		swap.AmountOut = float64(rayLogs[0].SwapBaseOut.AmountOut) / Decimals[mintAccountCoin.Decimals]
// 	}

// 	return &swap, nil
// }

func isSwapInstruction(tx *model.Tx, tokenAccsInfo *model.TokenAccsInfo, instr *solana.CompiledInstruction) bool {
	mints := map[solana.PublicKey]struct{}{}
	for i := range instr.Accounts {
		acc := tx.Transaction.Message.AccountKeys[instr.Accounts[i]]
		if mint, ok := tokenAccsInfo.Mints[acc]; ok {
			mints[mint] = struct{}{}
		}

		if len(mints) > 2 {
			return true
		}
	}

	return false
}

func inspectSwap(
	tx *model.Tx,
	poolAddr solana.PublicKey,
	transfers map[int]model.TokenTransferInternal,
	tokenAccsInfo *model.TokenAccsInfo,
	instrIdx, parentIdx int) ([]model.TokenTransferInternal, []model.Swap, []model.TokenTransferInternal, int) {
	swapTransfers := []model.TokenTransferInternal{}
	comissions := []model.TokenTransferInternal{}
	swaps := []model.Swap{}

	idx := instrIdx

	for ; idx < len(tx.Transaction.Message.Instructions); idx++ {
		if pIdx := tx.InstructionParents[idx]; parentIdx != -1 && pIdx != parentIdx {
			if len(swapTransfers) == 2 {
				swaps = append(swaps, model.Swap{
					UserAddress: swapTransfers[0].From.String(),
					DexAddress:  poolAddr.String(),

					TokenIn:  swapTransfers[0].Mint.String(),
					TokenOut: swapTransfers[1].Mint.String(),

					SymbolIn:  swapTransfers[0].Symbol,
					SymbolOut: swapTransfers[1].Symbol,

					AmountIn:    swapTransfers[0].Amount,
					DecimalsIn:  swapTransfers[0].Decimals,
					AmountOut:   swapTransfers[1].Amount,
					DecimalsOut: swapTransfers[1].Decimals,
				})
				swapTransfers = swapTransfers[:0]
			}
			return swapTransfers, swaps, comissions, idx
		}

		instr := tx.Transaction.Message.Instructions[idx]
		programID := tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]

		// if not swap instr or transfer - not interested
		if !isSwapInstruction(tx, tokenAccsInfo, &instr) &&
			!onlyTokenTransferPrograms.Contains(programID) {
			continue
		}

		transfer, ok := transfers[idx]
		if ok {
			replaced := false
			for i := range swapTransfers {
				if swapTransfers[i].Mint == transfer.Mint {
					if swapTransfers[i].From == transfer.From {
						replaced = true
						if swapTransfers[i].Amount.Cmp(transfer.Amount) == -1 {
							comissions = append(comissions, swapTransfers[i])
							swapTransfers[i] = transfer
							break
						} else {
							comissions = append(comissions, transfer)
							break
						}
					}
					if swapTransfers[i].To == transfer.From {
						swapTransfers[i].To = transfer.To
						replaced = true
					}
				}
			}
			if !replaced {
				swapTransfers = append(swapTransfers, transfer)
			}
		}

		if isSwapInstruction(tx, tokenAccsInfo, &instr) {
			newTransfers, newSwaps, newComissions, contIdx := inspectSwap(
				tx,
				programID,
				transfers,
				tokenAccsInfo,
				idx+1, tx.InstructionParents[idx+1],
			)

			if len(swapTransfers) == 2 {
				swaps = append(swaps, model.Swap{
					UserAddress: swapTransfers[0].From.String(),
					DexAddress:  poolAddr.String(),

					TokenIn:   swapTransfers[0].Mint.String(),
					TokenOut:  swapTransfers[1].Mint.String(),
					SymbolIn:  swapTransfers[0].Symbol,
					SymbolOut: swapTransfers[1].Symbol,
					AmountIn:  swapTransfers[0].Amount,
					AmountOut: swapTransfers[1].Amount,
				})
				swapTransfers = swapTransfers[:0]
			} else if len(swapTransfers) == 1 {
				if len(newSwaps) >= 1 {
					if swapTransfers[0].To.String() == newSwaps[0].UserAddress && swapTransfers[0].Amount == newSwaps[0].AmountIn {
						newSwaps[0].UserAddress = swapTransfers[0].To.String()
						swapTransfers = swapTransfers[:0]
					}
				}
			}
			swapTransfers = append(swapTransfers, newTransfers...)
			swaps = append(swaps, newSwaps...)
			comissions = append(comissions, newComissions...)

			idx = contIdx
		}
	}

	if len(swapTransfers) == 2 {
		swaps = append(swaps, model.Swap{
			UserAddress: swapTransfers[0].From.String(),
			DexAddress:  poolAddr.String(),

			TokenIn:   swapTransfers[0].Mint.String(),
			TokenOut:  swapTransfers[1].Mint.String(),
			SymbolIn:  swapTransfers[0].Symbol,
			SymbolOut: swapTransfers[1].Symbol,
			AmountIn:  swapTransfers[0].Amount,
			AmountOut: swapTransfers[1].Amount,
		})
		swapTransfers = swapTransfers[:0]
	}

	return swapTransfers, swaps, comissions, idx
}

func isSwapTxStage() shard.Stager {
	return shard.Stager{Stage: func(_ context.Context, job *shard.Job, respCh chan<- *shard.Job) {
		if !isSwapTx(job.Tx) {
			return
		}
		respCh <- job
	}, Name: "isSwapTxStage",
	}
}

func findSwaps(logger *slog.Logger, job *shard.Job) ([]model.TokenTransfer, []model.Swap, []model.TokenTransfer) {
	transfers := job.Res.(map[int]model.TokenTransferInternal)

	swapTransfers := []model.TokenTransfer{}
	swaps := []model.Swap{}
	comissions := []model.TokenTransfer{}

	idx := 0

	for idx < len(job.Tx.Transaction.Message.Instructions) {
		newSwapTransfers, newSwaps, newComissions, contIdx := inspectSwap(
			job.Tx,
			solana.PublicKey{},
			transfers,
			job.TokenAccsInfo,
			idx,
			-1,
		)

		for _, swap := range newSwapTransfers {
			swapTransfers = append(swapTransfers, model.TokenTransfer{
				Symbol:   swap.Symbol,
				Amount:   swap.Amount,
				Decimals: swap.Decimals,
				From:     swap.From.String(),
				To:       swap.To.String(),
				Mint:     swap.Mint.String(),
			})
		}
		swaps = append(swaps, newSwaps...)
		for _, swap := range newComissions {
			comissions = append(comissions, model.TokenTransfer{
				Symbol:   swap.Symbol,
				Amount:   swap.Amount,
				Decimals: swap.Decimals,
				From:     swap.From.String(),
				To:       swap.To.String(),
				Mint:     swap.Mint.String(),
			})
		}

		idx = contIdx
		if idx == 0 {
			break
		}
	}

	return swapTransfers, swaps, comissions
}

func detectSwapV2(job *shard.Job) ([]model.Swap, []model.TokenTransfer) {
	transfers := job.Res.(map[int]model.TokenTransferInternal)

	type swapTransfer struct {
		Idx      int
		transfer model.TokenTransferInternal
	}

	// remove transit transfers

	transferStack := &containers.Stack[swapTransfer]{}
	swapStack := &containers.Stack[model.Swap]{}

	fetchSwap := func(transfer1, transfer2 swapTransfer) *model.Swap {
		if !(transfer1.transfer.From.Equals(transfer2.transfer.To) &&
			transfer1.transfer.To.Equals(transfer2.transfer.From) &&
			!transfer1.transfer.Mint.Equals(transfer2.transfer.Mint)) {
			return nil
		}

		var pool solana.PublicKey
		instrIdx := transfer1.Idx
		for ; instrIdx >= 0; instrIdx-- {
			programIdx := job.Tx.Transaction.Message.Instructions[instrIdx].ProgramIDIndex
			program := job.Tx.Transaction.Message.AccountKeys[programIdx]
			if program.IsAnyOf(generalWithTokenTransferPrograms...) {
				continue
			}
			pool = program
			break
		}

		if pool.Equals(osolana.PumpSwapAMMAddress) {
			pfi := osolana.PumpFunInstruction{}
			if pfi.ParseAccs(job.Tx.Transaction, &job.Tx.Transaction.Message.Instructions[instrIdx]) {
				if transfer1.transfer.From.IsAnyOf(
					job.TokenAccsInfo.Owners[pfi.PoolBaseTokenAccount],
					job.TokenAccsInfo.Owners[pfi.PoolQuoteTokenAccount],
				) {
					transfer1, transfer2 = transfer2, transfer1
				}
			}
		}

		return &model.Swap{
			DexAddresses: solana.PublicKeySlice{pool},
			DexAddress:   pool.String(),
			UserAddress:  transfer1.transfer.From.String(),

			TokenIn:  transfer1.transfer.Mint.String(),
			TokenOut: transfer2.transfer.Mint.String(),

			DecimalsIn:  transfer1.transfer.Decimals,
			DecimalsOut: transfer2.transfer.Decimals,

			SymbolIn:  transfer1.transfer.Symbol,
			SymbolOut: transfer2.transfer.Symbol,

			AmountIn:  transfer1.transfer.Amount,
			AmountOut: transfer2.transfer.Amount,
		}
	}

	clueSwaps := func(swap1, swap2 model.Swap) *model.Swap {
		if swap1.UserAddress == swap2.UserAddress &&
			swap1.TokenOut == swap2.TokenIn &&
			swap1.AmountOut.Cmp(swap2.AmountIn) == 0 {
			dexTypes1 := swap1.DexTypes
			dexes := swap1.DexAddresses
			if len(dexTypes1) != 0 {
				if dexTypes1[len(dexTypes1)-1] == model.Intermediate {
					dexes = dexes[:len(dexes)-1]
					dexTypes1 = append(dexTypes1, model.Intermediate)
					dexes = append(dexes, swap2.DexAddresses...)
				}
			} else {
				dexTypes1 = append(dexTypes1, model.Begin, model.Intermediate)
				dexes = append(dexes, swap2.DexAddresses...)
			}

			swap1Dex := swap1.DexAddress
			if strings.Contains(swap1Dex, "→") {
				swap1Dex = "[ " + swap1Dex + " ]"
			}

			swap2Dex := swap2.DexAddress
			if strings.Contains(swap2Dex, "→") {
				swap2Dex = "[ " + swap2Dex + " ]"
			}

			return &model.Swap{
				DexTypes:     dexTypes1,
				DexAddresses: dexes,
				DexAddress:   fmt.Sprintf("%s → %s", swap1Dex, swap2Dex),
				UserAddress:  swap1.UserAddress,

				TokenIn:    swap1.TokenIn,
				DecimalsIn: swap1.DecimalsIn,
				AmountIn:   swap1.AmountIn,
				SymbolIn:   swap1.SymbolIn,

				TokenOut:    swap2.TokenOut,
				DecimalsOut: swap2.DecimalsOut,
				AmountOut:   swap2.AmountOut,
				SymbolOut:   swap2.SymbolOut,
			}
		}

		if swap1.UserAddress == swap2.UserAddress &&
			swap1.TokenIn == swap2.TokenIn &&
			swap1.TokenOut == swap2.TokenOut {
			swap1Dex := swap1.DexAddress
			if strings.Contains(swap1Dex, "→") {
				swap1Dex = "[ " + swap1Dex + " ]"
			}

			swap2Dex := swap2.DexAddress
			if strings.Contains(swap2Dex, "→") {
				swap2Dex = "[ " + swap2Dex + " ]"
			}

			return &model.Swap{
				DexTypes:     append(swap1.DexTypes, append(swap2.DexTypes, model.Added)...),
				DexAddresses: append(swap1.DexAddresses, swap2.DexAddresses...),
				DexAddress:   fmt.Sprintf("%s + %s", swap1Dex, swap2Dex),
				UserAddress:  swap1.UserAddress,

				TokenIn:    swap1.TokenIn,
				DecimalsIn: swap1.DecimalsIn,
				AmountIn:   new(big.Int).Add(swap1.AmountIn, swap2.AmountIn),
				SymbolIn:   swap1.SymbolIn,

				TokenOut:    swap2.TokenOut,
				DecimalsOut: swap2.DecimalsOut,
				AmountOut:   new(big.Int).Add(swap1.AmountOut, swap2.AmountOut),
				SymbolOut:   swap2.SymbolOut,
			}
		}

		if swap1.UserAddress != swap2.UserAddress &&
			swap1.AmountIn.Cmp(swap2.AmountIn) == 0 &&
			swap1.AmountOut.Cmp(swap2.AmountOut) == 0 {

			swap1Dex := swap1.DexAddress
			if strings.Contains(swap1Dex, "→") {
				swap1Dex = "[ " + swap1Dex + " ]"
			}

			swap2Dex := swap2.DexAddress
			if strings.Contains(swap2Dex, "→") {
				swap2Dex = "[ " + swap2Dex + " ]"
			}

			return &model.Swap{
				DexTypes:     append(swap1.DexTypes, append(swap2.DexTypes, model.Added)...),
				DexAddresses: append(swap1.DexAddresses, swap2.DexAddresses...),
				DexAddress:   fmt.Sprintf("%s X %s", swap2Dex, swap1Dex),
				UserAddress:  swap2.UserAddress,

				TokenIn:    swap1.TokenIn,
				DecimalsIn: swap1.DecimalsIn,
				AmountIn:   swap1.AmountIn,
				SymbolIn:   swap1.SymbolIn,

				TokenOut:    swap2.TokenOut,
				DecimalsOut: swap2.DecimalsOut,
				AmountOut:   swap2.AmountOut,
				SymbolOut:   swap2.SymbolOut,
			}
		}

		return nil
	}

	sts := make([]swapTransfer, 0, len(transfers))

	for i := range transfers {
		sts = append(sts, swapTransfer{
			Idx:      i,
			transfer: transfers[i],
		})
	}

	sort.Slice(sts, func(i, j int) bool {
		return sts[i].Idx < sts[j].Idx
	})

	for i := range sts {
		prevTransfer, ok := transferStack.Peek()
		if !ok {
			transferStack.Push(sts[i])
			continue
		}

		swap := fetchSwap(prevTransfer, sts[i])
		if swap == nil {
			transferStack.Push(sts[i])
			continue
		}

		transferStack.Pop()
		swapStack.Push(*swap)
		for {
			swap2, ok := swapStack.Pop()
			if !ok {
				break
			}

			swap1, ok := swapStack.Pop()
			if !ok {
				swapStack.Push(swap2)
				break
			}

			cluedSwap := clueSwaps(swap1, swap2)
			if cluedSwap == nil {
				swapStack.Push(swap1)
				swapStack.Push(swap2)
				break
			}

			swapStack.Push(*cluedSwap)
		}
	}

	swaps := make([]model.Swap, 0, swapStack.Len())

	for {
		swap, ok := swapStack.Pop()
		if !ok {
			break
		}

		swaps = append(swaps, swap)
	}

	slices.Reverse(swaps)

	transfersRes := make([]model.TokenTransfer, 0, transferStack.Len())
	for {
		transfer, ok := transferStack.Pop()
		if !ok {
			break
		}

		transfersRes = append(transfersRes, model.TokenTransfer{
			Symbol:   transfer.transfer.Symbol,
			Amount:   transfer.transfer.Amount,
			Decimals: transfer.transfer.Decimals,
			From:     transfer.transfer.From.String(),
			To:       transfer.transfer.To.String(),
			Mint:     transfer.transfer.Mint.String(),
		})
	}

	slices.Reverse(transfersRes)

	return swaps, transfersRes
}

func (sh *SwapHandler) filter() shard.Stager {
	return shard.Stager{Stage: func(ctx context.Context, job *shard.Job, respCh chan<- *shard.Job) {
		defer func() {
			if r := recover(); r != nil {
				sh.logger.Error("recovered", "r", r, "txHash", job.Tx.Transaction.Signatures[0], "stacktrace", debug.Stack())
			}
		}()

		_, ok := job.Res.(map[int]model.TokenTransferInternal)
		if !ok {
			sh.logger.Error("got unexpected type")
			return
		}

		accs := make(solana.PublicKeySlice, len(job.Tx.Transaction.Message.AccountKeys))
		copy(accs, job.Tx.Transaction.Message.AccountKeys)
		accs = append(accs, maps.Values(job.TokenAccsInfo.Owners)...)
		accs = append(accs, maps.Values(job.TokenAccsInfo.Mints)...)

		accs = accs.Dedupe()

		related := false

		for _, acc := range accs {
			if _, ok := sh.GetFilterByAddress(acc.String()); ok {
				related = true
				break
			}
		}

		if !related {
			return
		}

		swaps, _ := detectSwapV2(job)

		results := []any{}

		for _, swap := range swaps {
			amountInUSD, err := sh.GetUSDAmount(ctx, swap.TokenIn, format.TokenAmount(swap.AmountIn, swap.DecimalsIn), job.Tx.Slot)
			if err != nil {
				job.Err = err
				respCh <- job
				return
			}

			swap.AmountInUSD = amountInUSD

			amountOutUSD, err := sh.GetUSDAmount(ctx, swap.TokenOut, format.TokenAmount(swap.AmountOut, swap.DecimalsOut), job.Tx.Slot)
			if err != nil {
				job.Err = err
				respCh <- job
				return
			}

			swap.AmountOutUSD = amountOutUSD

			if swap.AmountInUSD.Units == 0 && swap.AmountInUSD.Nanos == 0 {
				swap.AmountInUSD.Units = swap.AmountOutUSD.Units
				swap.AmountInUSD.Nanos = swap.AmountOutUSD.Nanos
			}

			if swap.AmountOutUSD.Units == 0 && swap.AmountOutUSD.Nanos == 0 {
				swap.AmountOutUSD.Units = swap.AmountInUSD.Units
				swap.AmountOutUSD.Nanos = swap.AmountInUSD.Nanos
			}

			checkAccs := append(
				swap.DexAddresses,
				solana.MustPublicKeyFromBase58(swap.UserAddress),
				solana.MustPublicKeyFromBase58(swap.TokenIn),
				solana.MustPublicKeyFromBase58(swap.TokenOut),
			)

			userFilters := map[types.UserID]map[types.FilterID]struct{}{}

			for _, acc := range checkAccs {
				filterID, users := sh.GetUsersByFilterAndRule(acc.String(), swap.AmountInUSD)
				if len(users) == 0 {
					continue
				}
				for _, user := range users {
					if userFilters[user] == nil {
						userFilters[user] = make(map[types.FilterID]struct{}, len(users))
					}
					userFilters[user][filterID] = struct{}{}
				}
			}

			for userId, filters := range userFilters {
				filterSlice := maps.Keys(filters)
				filters := make([]model.Filters, 0, len(filterSlice))
				for _, filterId := range filterSlice {
					filters = append(filters, model.Filters{
						FilterID:   filterId,
						FilterType: sh.GetFilterTypeByFilterID(filterId),
						FilterName: sh.GetFilterNameByFilterID(filterId),
					})
				}
				results = append(results, model.Swaps{
					Filters:   filters,
					UserID:    userId,
					TxHash:    job.Tx.Transaction.Signatures[0].String(),
					Swaps:     []model.Swap{swap},
					Transfers: []model.TokenTransfer{},
				})
			}

		}

		// iterate over instruction
		// if instruction is swap (2 mint accounts in instruction)
		// inspectSwap (2 mint accs, parentIdx)

		// if transfer {mint A}, add mint address to swapMints{A}, add transfer data {Transfer}
		// if transfer {mint A}, add mint address to swapMints{A},
		// 		check prev similiar transfer, if similiar mint and former transfer dest is the latter src join them into 1 transfer
		// 		check prev similiar transfer, if = mint and former src == latter src -> if less than previous similiar mint -> add comission data, remove min previous transfer

		// 1) if transfer {mint B}, add mint address to swapMints{A,B} -> if two, fetch previous transfer -> create 1 swap
		// 2) if swap, return inspectSwap(pool address, parentIdx)

		// if instr.idx does not have || have another parentIdx in map -> return

		job.Res = results
		respCh <- job
	}, Name: "SwapHandlerStage",
	}
}
