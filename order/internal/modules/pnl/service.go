package pnl

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/neversi/solana-hackaton/order/internal/models"
)

type Pricer interface {
	GetPriceInUSD(tokenAddresses string) (models.Price, error)
	UpdatePrices(tokens []string) error
}

type OrderGetter interface {
	GetTraders(ctx context.Context) ([]string, error)
	GetTokens(ctx context.Context) ([]string, error)
	GetOrders(ctx context.Context, trader string, status ...string) ([]models.Order, error)
}

type Service struct {
	orderStats map[string][]models.OrderStat
	orderMutex sync.RWMutex

	tokenPrices   map[string]float64
	tokenDecimals map[string]int

	pricer      Pricer
	orderGetter OrderGetter
}

func NewService(pricer Pricer, orderGetter OrderGetter) *Service {
	return &Service{
		orderStats:  make(map[string][]models.OrderStat),
		pricer:      pricer,
		orderGetter: orderGetter,
	}
}

func (s *Service) GetOrdersPnL(trader string) map[int]models.OrderStat {
	s.orderMutex.RLock()
	defer s.orderMutex.RUnlock()
	t := map[int]models.OrderStat{}
	orders := s.orderStats[trader]
	for _, order := range orders {
		t[order.ID] = order
	}
	return t
}

func (s *Service) Start(ctx context.Context) error {
	ticker := time.NewTicker(1 * time.Second)
	tickerPrice := time.NewTicker(3 * time.Second)
	if err := s.updateTokenPrices(ctx); err != nil {
		return err
	}

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-tickerPrice.C:
				if err := s.updateTokenPrices(ctx); err != nil {
					log.Println("ERROR updating token prices:", err)
				}
			case <-ticker.C:
				if err := s.updateStats(ctx); err != nil {
					log.Println("ERROR updating stats:", err)
				}
			case <-ctx.Done():
				return
			}
		}

	}()

	return nil
}

func (s *Service) updateTokenPrices(ctx context.Context) error {
	tokens, err := s.orderGetter.GetTokens(ctx)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}

	for i := 0; i < len(tokens); i += 50 {
		end := i + 50
		if end > len(tokens) {
			end = len(tokens)
		}
		batch := tokens[i:end]
		if err := s.pricer.UpdatePrices(batch); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) updateStats(ctx context.Context) error {
	tokens, err := s.orderGetter.GetTokens(ctx)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}

	traders, err := s.orderGetter.GetTraders(ctx)
	if err != nil {
		return err
	}

	for _, trader := range traders {
		orders, err := s.orderGetter.GetOrders(ctx, trader, "OPENED")
		if err != nil {
			continue
		}

		var stats []models.OrderStat
		for _, order := range orders {
			price, err := s.pricer.GetPriceInUSD(order.TokenAddress)
			if err != nil {
				log.Printf("ERROR price get error: %v", err)
				continue
			}

			decs := 1
			for i := 0; i < price.Decimals; i++ {
				decs *= 10
			}

			unrealizedValue := float64(order.BuyAmount-order.SellAmount) * price.USD / float64(decs) // todo decimals
			realizedValue := order.SellAmountInUSD

			unrealizedPnL := unrealizedValue / order.BuyAmountInUSD * 100
			realizedPnL := (order.SellAmountInUSD - order.BuyAmountInUSD) / order.BuyAmountInUSD * 100

			stats = append(stats, models.OrderStat{
				ID:              order.ID,
				TokenAddress:    order.TokenAddress,
				BuyAmount:       order.BuyAmount,
				BuyAmountInUSD:  order.BuyAmountInUSD,
				SellAmount:      order.SellAmount,
				SellAmountInUSD: order.SellAmountInUSD,
				PnL:             unrealizedPnL + realizedPnL,
				PnLInUSD:        unrealizedValue + realizedValue - order.BuyAmountInUSD,
			})
		}

		s.orderMutex.Lock()
		s.orderStats[trader] = stats
		s.orderMutex.Unlock()
	}

	return nil
}
