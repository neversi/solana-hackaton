package pools

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

type ConstantProductPool struct {
	solCli *osolana.SolanaClient
	poller *accountpoller.AccountPoller

	ammConfigs solana.PublicKeySlice

	poolInfoMu sync.RWMutex
	poolInfos  map[solana.PublicKey]*model.PoolInfo
}

var _ Pooler = (*ConstantProductPool)(nil)

func NewConstantProductPool(
	solCli *osolana.SolanaClient,
	poller *accountpoller.AccountPoller,
) (*ConstantProductPool, error) {
	cp := ConstantProductPool{
		solCli:    solCli,
		poller:    poller,
		poolInfos: map[solana.PublicKey]*model.PoolInfo{},
	}

	ammConfigs, err := cp.solCli.GetProgramAccounts(
		context.Background(),
		osolana.RaydiumCpmmNew,
		[]rpc.RPCFilter{
			{
				DataSize: osolana.CPMM_AMM_CONFIG_LEN,
			},
			{
				Memcmp: &rpc.RPCFilterMemcmp{
					Offset: 0,
					Bytes:  osolana.AmmConfigCPMMDisc[:],
				},
			},
		})
	if err != nil {
		return nil, err
	}

	cp.ammConfigs = ammConfigs

	return &cp, nil
}

func (cp *ConstantProductPool) Address() solana.PublicKey {
	return osolana.RaydiumCpmmNew
}

func (cp *ConstantProductPool) FetchTokenPoolStates(token solana.PublicKey) ([]*osolana.PoolState, error) {
	pdas := map[solana.PublicKey]osolana.Unpacker{}

	for _, ammConfig := range cp.ammConfigs {
		pda, err := osolana.GeneratePoolStatePDA(
			ammConfig, solana.SolMint, token,
		)
		if err != nil {
			return nil, err
		}
		pdas[*pda] = &osolana.PoolState{}
	}

	cp.poller.RequestBlocked(nil, pdas)

	validPS := []*osolana.PoolState{}

	for _, acc := range pdas {
		ps := acc.(*osolana.PoolState)

		if ps.AmmConfig.IsZero() {
			continue
		}

		validPS = append(validPS, ps)
	}

	return validPS, nil
}

func (cp *ConstantProductPool) FetchPoolState(psPda solana.PublicKey) ([]*osolana.PoolState, error) {
	ps := osolana.PoolState{}

	accs := map[solana.PublicKey]osolana.Unpacker{
		psPda: &ps,
	}

	cp.poller.RequestBlocked(
		accs, nil,
	)

	return []*osolana.PoolState{&ps}, nil
}

func (cp *ConstantProductPool) FetchPoolInfo(psPda solana.PublicKey, psFetcher func(solana.PublicKey) ([]*osolana.PoolState, error)) (*model.PoolInfo, error) {
	token0 := osolana.TokenAccountData{}
	token1 := osolana.TokenAccountData{}

	pss, err := psFetcher(psPda)
	if err != nil {
		return nil, err
	}

	if len(pss) == 0 {
		return nil, errors.New("there is no pool state for this pair")
	}

	ps := pss[0]

	tokenAccs := map[solana.PublicKey]osolana.Unpacker{
		ps.Token0Vault: &token0,
		ps.Token1Vault: &token1,
	}

	cp.poller.RequestBlocked(nil, tokenAccs)

	pi := model.PoolInfo{
		Pool: psPda,

		Token0Mint: ps.Token0Mint,
		Token1Mint: ps.Token1Mint,

		Reserves0: big.NewInt(int64(token0.Amount)),
		Reserves1: big.NewInt(int64(token1.Amount)),

		Decimals0: int16(ps.Mint0Decimals),
		Decimals1: int16(ps.Mint1Decimals),

		LastUpdated: time.Now().Unix(),
	}

	pi.CalcPriceFromReserves()

	return &pi, nil
}

func (cp *ConstantProductPool) ApplySwaps(tx *model.Tx) ([]*model.PoolInfo, error) {
	swapEvents, err := osolana.ParseSwapEvents(tx.LogMessages)
	if err != nil {
		return nil, err
	}

	if len(swapEvents) == 0 {
		return nil, nil
	}

	instructions := make([]solana.CompiledInstruction, len(tx.Transaction.Message.Instructions))
	copy(instructions, tx.Transaction.Message.Instructions)

	pis := []*model.PoolInfo{}

	for _, swapEvent := range swapEvents {
		poolID := swapEvent.PoolID
		startIdx := 0
		for idx, instr := range instructions {
			if tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].Equals(osolana.RaydiumCpmmNew) {
				startIdx = idx + 1
				cpi := osolana.CpmmSwapInstruction{}
				if cpi.ParseAccs(tx.Transaction, &instr) && poolID.Equals(cpi.PoolState) {
					pi, err := cp.UpdatePoolInfo(cpi.PoolState, swapEvent, cpi)
					if err != nil {
						return nil, err
					}
					pis = append(pis, pi)

					break
				}
				continue
			}
			if startIdx < len(instructions) {
				instructions = instructions[startIdx:]
			}
		}
	}

	return pis, nil
}

func (cp *ConstantProductPool) UpdatePoolInfo(
	psPDA solana.PublicKey,
	swapInfo osolana.SwapEvent,
	cpi osolana.CpmmSwapInstruction,
) (*model.PoolInfo, error) {
	cp.poolInfoMu.RLock()
	pi, ok := cp.poolInfos[psPDA]
	cp.poolInfoMu.RUnlock()
	if !ok {
		pss, err := cp.FetchPoolState(psPDA)
		if err != nil {
			return nil, err
		}

		if len(pss) == 0 {
			return nil, errors.New("no such pool state")
		}

		ps := pss[0]
		pi = &model.PoolInfo{
			Pool:       psPDA,
			Token0Mint: ps.Token0Mint,
			Token1Mint: ps.Token1Mint,
			Decimals0:  int16(ps.Mint0Decimals),
			Decimals1:  int16(ps.Mint1Decimals),
		}
	}

	inputVaultReserves := big.NewInt(int64(swapInfo.InputVaultBefore + swapInfo.InputAmount))
	outputVaultReserves := big.NewInt(int64(swapInfo.OutputVaultBefore - swapInfo.OutputAmount))

	switch cpi.MintInput {
	case pi.Token0Mint:
		pi.Reserves0 = inputVaultReserves
		pi.Reserves1 = outputVaultReserves
	case pi.Token1Mint:
		pi.Reserves0 = outputVaultReserves
		pi.Reserves1 = inputVaultReserves
	}
	pi.LastUpdated = time.Now().Unix()

	pi.CalcPriceFromReserves()

	cp.poolInfoMu.Lock()
	cp.poolInfos[psPDA] = pi
	cp.poolInfoMu.Unlock()

	return pi, nil
}

// TODO
// написать логику парсинга рэй логов с инструкциями
//
// Добавить слот к информации о транзакциях
