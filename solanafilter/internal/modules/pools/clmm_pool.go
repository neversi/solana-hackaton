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

type CLMMPool struct {
	solCli *osolana.SolanaClient
	poller *accountpoller.AccountPoller

	ammConfigs solana.PublicKeySlice

	poolInfoMu sync.RWMutex
	poolInfos  map[solana.PublicKey]*model.PoolInfo
}

var _ Pooler = (*CLMMPool)(nil)

func NewCLMMPool(
	solCli *osolana.SolanaClient,
	poller *accountpoller.AccountPoller,
) (*CLMMPool, error) {
	cp := CLMMPool{
		solCli:    solCli,
		poller:    poller,
		poolInfos: map[solana.PublicKey]*model.PoolInfo{},
	}

	ammConfigs, err := cp.solCli.GetProgramAccounts(
		context.Background(),
		osolana.RaydiumCLMM,
		[]rpc.RPCFilter{
			{
				DataSize: osolana.CLMM_AMM_CONFIG_LEN,
			},
			{
				Memcmp: &rpc.RPCFilterMemcmp{
					Offset: 0,
					Bytes:  osolana.AmmConfigCLMMDisc[:],
				},
			},
		})
	if err != nil {
		return nil, err
	}

	cp.ammConfigs = ammConfigs

	return &cp, nil
}

func (cp *CLMMPool) Address() solana.PublicKey {
	return osolana.RaydiumCpmmNew
}

func (cp *CLMMPool) FetchTokenPoolStates(token solana.PublicKey) ([]*osolana.PoolStateCLMM, error) {
	pdas := map[solana.PublicKey]osolana.Unpacker{}

	for _, ammConfig := range cp.ammConfigs {
		pda, err := osolana.GeneratePoolStatePDA(
			ammConfig, solana.SolMint, token,
		)
		if err != nil {
			return nil, err
		}
		pdas[*pda] = &osolana.PoolStateCLMM{}
	}

	cp.poller.RequestBlocked(pdas, nil)

	validPS := []*osolana.PoolStateCLMM{}

	for _, acc := range pdas {
		ps := acc.(*osolana.PoolStateCLMM)

		if ps.AmmConfig.IsZero() {
			continue
		}

		validPS = append(validPS, ps)
	}

	return validPS, nil
}

func (cp *CLMMPool) FetchPoolState(psPda solana.PublicKey) ([]*osolana.PoolStateCLMM, error) {
	ps := osolana.PoolStateCLMM{}

	accs := map[solana.PublicKey]osolana.Unpacker{
		psPda: &ps,
	}

	cp.poller.RequestBlocked(
		accs, nil,
	)

	return []*osolana.PoolStateCLMM{&ps}, nil
}

func (cp *CLMMPool) FetchPoolInfo(psPda solana.PublicKey, psFetcher func(solana.PublicKey) ([]*osolana.PoolStateCLMM, error)) (*model.PoolInfo, error) {
	// token0 := osolana.TokenAccountData{}
	// token1 := osolana.TokenAccountData{}

	pss, err := psFetcher(psPda)
	if err != nil {
		return nil, err
	}

	if len(pss) == 0 {
		return nil, errors.New("there is no pool state for this pair")
	}

	ps := pss[0]

	// tokenAccs := map[solana.PublicKey]osolana.Unpacker{
	// 	ps.TokenVault0: &token0,
	// 	ps.TokenVault1: &token1,
	// }

	// cp.poller.RequestBlocked(nil, tokenAccs)

	sqrtPrice := new(big.Int).SetBytes(ps.SqrtPrice.Bytes())

	price := osolana.SqrtPriceToPrice(sqrtPrice, int(ps.MintDecimals0), int(ps.MintDecimals1))

	pi := model.PoolInfo{
		Pool: psPda,

		Token0Mint: ps.Mint0,
		Token1Mint: ps.Mint1,

		Decimals0: int16(ps.MintDecimals0),
		Decimals1: int16(ps.MintDecimals1),

		Price: price,

		LastUpdated: time.Now().Unix(),
	}

	return &pi, nil
}

func (cp *CLMMPool) ApplySwaps(tx *model.Tx) ([]*model.PoolInfo, error) {
	swapEvents, err := osolana.ParseSwapEventsCLMM(tx.LogMessages)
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
		poolID := swapEvent.PoolState
		startIdx := 0
		for idx, instr := range instructions {
			if tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].Equals(osolana.RaydiumCLMM) {
				startIdx = idx + 1
				cpi := osolana.CLMMSwapInstruction{}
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
		}
		if startIdx < len(instructions) {
			instructions = instructions[startIdx:]
		}
	}

	return pis, nil
}

func (cp *CLMMPool) UpdatePoolInfo(
	psPDA solana.PublicKey,
	swapInfo osolana.SwapEventCLMM,
	cpi osolana.CLMMSwapInstruction,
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
			Token0Mint: ps.Mint0,
			Token1Mint: ps.Mint1,
			Decimals0:  int16(ps.MintDecimals0),
			Decimals1:  int16(ps.MintDecimals1),
		}
	}

	sqrtPrice := new(big.Int).SetBytes(swapInfo.SqrtPrice.Bytes())

	pi.Price = osolana.SqrtPriceToPrice(sqrtPrice, int(pi.Decimals0), int(pi.Decimals1))

	cp.poolInfoMu.Lock()
	cp.poolInfos[psPDA] = pi
	cp.poolInfoMu.Unlock()

	return pi, nil
}
