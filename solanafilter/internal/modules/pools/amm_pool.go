package pools

import (
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

/*
Parse Ray Logs -> []rayLogs
for instr if ray swap instr
pop(rayLogs) -> rayLog, get ray Amm Info (get decimals)
rayLog.TotalPC, rayLog.TotalCoin
*/

type AMMPool struct {
	solCli *osolana.SolanaClient
	poller *accountpoller.AccountPoller

	poolInfoMu sync.RWMutex
	poolInfos  map[solana.PublicKey]*model.PoolInfo
}

var _ Pooler = (*AMMPool)(nil)

func NewAMMPool(
	solCli *osolana.SolanaClient,
	poller *accountpoller.AccountPoller,
) (*AMMPool, error) {
	cp := AMMPool{
		solCli:    solCli,
		poller:    poller,
		poolInfos: map[solana.PublicKey]*model.PoolInfo{},
	}

	return &cp, nil
}

func (cp *AMMPool) Address() solana.PublicKey {
	return osolana.RaydiumAMMAddress
}

func (cp *AMMPool) FetchPoolState(psPda solana.PublicKey) ([]*osolana.AmmInfo, error) {
	ps := osolana.AmmInfo{}

	accs := map[solana.PublicKey]osolana.Unpacker{
		psPda: &ps,
	}

	cp.poller.RequestBlocked(
		accs,
		nil,
	)

	return []*osolana.AmmInfo{&ps}, nil
}

func (cp *AMMPool) FetchPoolInfo(psPda solana.PublicKey, psFetcher func(solana.PublicKey) ([]*osolana.AmmInfo, error)) (*model.PoolInfo, error) {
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
		ps.CoinVault: &token0,
		ps.PCVault:   &token1,
	}

	cp.poller.RequestBlocked(nil, tokenAccs)

	pi := model.PoolInfo{
		Pool: psPda,

		Token0Mint: ps.CoinVault,
		Token1Mint: ps.PCVault,

		Reserves0: big.NewInt(int64(token0.Amount)), // nolint:gosec
		Reserves1: big.NewInt(int64(token1.Amount)), // nolint:gosec

		Decimals0: int16(ps.CoinDecimals), // nolint:gosec
		Decimals1: int16(ps.PCDecimals),   // nolint:gosec

		LastUpdated: time.Now().Unix(),
	}

	pi.CalcPriceFromReserves()

	return &pi, nil
}

func (cp *AMMPool) ApplySwaps(tx *model.Tx) ([]*model.PoolInfo, error) {
	swapEvents, err := osolana.ParseRayLog(tx.LogMessages)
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
		startIdx := 0
		for idx, instr := range instructions {
			if tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].Equals(osolana.RaydiumAMMAddress) {
				startIdx = idx + 1
				cpi := osolana.RaydiumAMMInstructionData{}
				if err := cpi.Unpack(instr.Data); err != nil {
					if errors.Is(err, osolana.UnsupportedRaydiumInstructions) {
						continue
					}
					return nil, err
				}
				if cpi.ParseAccs(tx.Transaction, &instr) {
					if cpi.AMMAccount.Equals(solana.MustPublicKeyFromBase58("7XawhbbxtsRcQA8KTkHT9f9nc6d69UwqCDh6U5EEbEmX")) {
					}
					pi, err := cp.UpdatePoolInfo(cpi.AMMAccount, swapEvent, cpi)
					if err != nil {
						return nil, err
					}
					pi.Tx = string(tx.Transaction.Signatures[0].String())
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

func (cp *AMMPool) UpdatePoolInfo(
	psPDA solana.PublicKey,
	swapInfo osolana.RayLog,
	cpi osolana.RaydiumAMMInstructionData,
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
			Token0Mint: ps.CoinVaultMint,
			Token1Mint: ps.PCVaultMint,
			Decimals0:  int16(ps.CoinDecimals), // nolint:gosec
			Decimals1:  int16(ps.PCDecimals),   // nolint:gosec
		}
	}

	var inputVaultReserves, outputVaultReserves *big.Int

	switch swapInfo.Type {
	case osolana.SwapBaseInLog:
		if swapInfo.SwapBaseIn.AmountOut == 0 {
			return nil, nil
		}
		switch swapInfo.SwapBaseIn.Direction {
		case osolana.Coin2PC:
			inputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseIn.PoolCoin + swapInfo.SwapBaseIn.AmountIn))
			outputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseIn.PoolPC - swapInfo.SwapBaseIn.AmountOut))
		case osolana.PC2Coin:
			inputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseIn.PoolCoin - swapInfo.SwapBaseIn.AmountOut))
			outputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseIn.PoolPC + swapInfo.SwapBaseIn.AmountIn))
		}
	case osolana.SwapBaseOutLog:
		if swapInfo.SwapBaseOut.DeductIn == 0 {
			return nil, nil
		}
		switch swapInfo.SwapBaseOut.Direction {
		case osolana.Coin2PC:
			inputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseOut.PoolCoin + swapInfo.SwapBaseOut.DeductIn))
			outputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseOut.PoolPC - swapInfo.SwapBaseOut.AmountOut))
		case osolana.PC2Coin:
			inputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseOut.PoolCoin - swapInfo.SwapBaseOut.AmountOut))
			outputVaultReserves = big.NewInt(int64(swapInfo.SwapBaseOut.PoolPC + swapInfo.SwapBaseOut.DeductIn))
		}
	}

	pi.Reserves0 = inputVaultReserves
	pi.Reserves1 = outputVaultReserves
	pi.LastUpdated = time.Now().Unix()

	pi.CalcPriceFromReserves()

	cp.poolInfoMu.Lock()
	cp.poolInfos[psPDA] = pi
	cp.poolInfoMu.Unlock()

	return pi, nil
}
