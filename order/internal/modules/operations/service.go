package operations

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/order/internal/models"
)

type OrderManager interface {
	StartBuy(ctx context.Context, traderAddress, tokenAddress string) (int, error)
	FailBuy(ctx context.Context, actionID int) error
	ExecuteBuy(ctx context.Context, actionID int, amount int64, price float64) error

	StartSell(ctx context.Context, traderAddress, tokenAddress string, sellAmount int64) (int, error)
	FailSell(ctx context.Context, actionID int) error
	ExecuteSell(ctx context.Context, actionID int, price float64) error

	GetOrders(ctx context.Context, trader string, status ...string) ([]models.Order, error)
}

type Swapper interface {
	BuyToken(ctx context.Context, traderAddress, tokenAddress string, amount int64, decimals int64) (float64, int64, error)
	SellToken(ctx context.Context, traderAddress, tokenAddress string, amount int64, decimals int64) (float64, error)
}

type Service struct {
	om      OrderManager
	swapper Swapper
}

func NewService(om OrderManager, swapper Swapper) *Service {
	return &Service{
		om:      om,
		swapper: swapper,
	}
}

func (s *Service) Buy(ctx context.Context, traderAddress, tokenAddress string, buyAmount int64, decimals int64) (float64, error) {
	success := false
	actionID, err := s.om.StartBuy(ctx, traderAddress, tokenAddress)
	if err != nil {
		return 0, err
	}
	defer func() {
		if !success {
			if err := s.om.FailBuy(ctx, actionID); err != nil {
				log.Println("ERROR: failed to mark buy action as failed:", err)
			}
		}
	}()

	price, receivedAmount, err := s.swapper.BuyToken(ctx, traderAddress, tokenAddress, buyAmount, decimals)
	if err != nil {
		return 0, err
	}

	if err := s.om.ExecuteBuy(ctx, actionID, receivedAmount, price); err != nil {
		return 0, err
	}
	success = true

	return price, nil
}

func (s *Service) Sell(ctx context.Context, traderAddress, tokenAddress string, sellAmount int64, decimals int64) (float64, error) {
	success := false
	actionID, err := s.om.StartSell(ctx, traderAddress, tokenAddress, sellAmount)
	if err != nil {
		return 0, err
	}
	defer func() {
		if !success {
			if err := s.om.FailSell(ctx, actionID); err != nil {
				log.Println("ERROR: failed to mark sell action as failed:", err)
			}
		}

	}()

	price, err := s.swapper.SellToken(ctx, traderAddress, tokenAddress, sellAmount, decimals)
	if err != nil {
		return 0, err
	}

	if err := s.om.ExecuteSell(ctx, actionID, price); err != nil {
		return 0, err
	}
	success = true

	return price, nil
}

func (s *Service) GetOrders(ctx context.Context, trader string) ([]models.Order, error) {
	return s.om.GetOrders(ctx, trader)
}
