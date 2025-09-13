package pools

import (
	"errors"
	"math/big"
	"sync"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

type OrcaPool struct {
	solCli *osolana.SolanaClient
	poller *accountpoller.AccountPoller

	poolInfoMu sync.RWMutex
	poolInfos  map[solana.PublicKey]*model.PoolInfo
}

// var _ Pooler = (*OrcaPool)(nil)

func NewOrcaPool(
	solCli *osolana.SolanaClient,
	poller *accountpoller.AccountPoller,
) (*OrcaPool, error) {
	return &OrcaPool{
		solCli:    solCli,
		poller:    poller,
		poolInfos: map[solana.PublicKey]*model.PoolInfo{},
	}, nil
}

func (op *OrcaPool) Address() solana.PublicKey {
	return osolana.OrcaWhirlPoolAddress
}

type ExtendedWhirlpool struct {
	w         *osolana.Whirlpool
	DecimalsA uint8
	DecimalsB uint8
}

func (cp *OrcaPool) FetchPoolState(psPda solana.PublicKey) ([]*ExtendedWhirlpool, error) {
	ps := osolana.Whirlpool{}

	accs := map[solana.PublicKey]osolana.Unpacker{
		psPda: &ps,
	}

	cp.poller.RequestBlocked(
		accs, nil,
	)

	mintA := osolana.MintAccountData{}
	mintB := osolana.MintAccountData{}

	accs = map[solana.PublicKey]osolana.Unpacker{}
	accs[ps.TokenMintA] = &mintA
	accs[ps.TokenMintB] = &mintB

	cp.poller.RequestBlocked(
		accs, nil,
	)

	return []*ExtendedWhirlpool{
		{
			w:         &ps,
			DecimalsA: mintA.Decimals,
			DecimalsB: mintB.Decimals,
		},
	}, nil
}

func (cp *OrcaPool) ApplySwaps(tx *model.Tx) ([]*model.PoolInfo, error) {
	swapEvents := osolana.ParseOrcaSwapEvents(tx.LogMessages)
	if len(swapEvents) == 0 {
		return nil, nil
	}

	instructions := make([]solana.CompiledInstruction, len(tx.Transaction.Message.Instructions))
	copy(instructions, tx.Transaction.Message.Instructions)

	res := make([]*model.PoolInfo, 0)

	twoHop := 0

	for _, swapEvent := range swapEvents {
		startIdx := 0
		for idx, instr := range instructions {
			if tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex].Equals(osolana.OrcaWhirlPoolAddress) {
				startIdx = idx + 1
				cpi := osolana.OrcaInstruction{}
				if err := cpi.Unpack(instr.Data); err != nil {
					if errors.Is(err, osolana.UnsupportedOrcaInstructions) {
						continue
					}
					return nil, err
				}

				if cpi.ParseAccs(tx.Transaction, &instr) {
					pi, err := cp.UpdatePoolInfoSwap(swapEvent.Event)
					if err != nil {
						return nil, err
					}
					res = append(res, pi)
					break
				}

				continue
			}
			if startIdx < len(instructions) {
				if twoHop != 1 {
					instructions = instructions[startIdx:]
					twoHop = 0
				}
			}
		}
	}

	return res, nil
}

func (cp *OrcaPool) UpdatePoolInfoSwap(se osolana.TradeEvent) (*model.PoolInfo, error) {
	psPDA := se.Pool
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
			Token0Mint: ps.w.TokenMintA,
			Token1Mint: ps.w.TokenMintB,

			Decimals0: int16(ps.DecimalsA),
			Decimals1: int16(ps.DecimalsB),
		}

	}

	sqrtPrice := new(big.Int).SetBytes(se.PostSqrtPrice.Bytes())

	pi.Price = osolana.SqrtPriceToPrice(sqrtPrice, int(pi.Decimals0), int(pi.Decimals1))

	cp.poolInfoMu.Lock()
	cp.poolInfos[psPDA] = pi
	cp.poolInfoMu.Unlock()

	return pi, nil
}
