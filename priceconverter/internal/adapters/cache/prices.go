package cache

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/goccy/go-json"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/redis/go-redis/v9"
)

type PriceData struct {
	Price     string
	Timestamp uint64
}

const (
	GraphPrefix = "pricegraph" // pricegraph:<blockchain>:<token0>:<token1>:<pool>
)

func assembleGraphPriceKey(price models.Price) string {
	return fmt.Sprintf("%s:%s:%s:%s:%s", GraphPrefix, price.Blockchain, price.Token0, price.Token1, price.Pool)
}

func disassembleKey(key string) (*models.Price, error) {
	strs := strings.Split(key, ":")
	if len(strs) != 5 {
		return nil, fmt.Errorf("invalid key: %s", key)
	}
	// KEYS pricegraph:SOL:Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB:So11111111111111111111111111111111111111112:*
	return &models.Price{
		Blockchain: strs[1],
		Token0:     strs[2],
		Token1:     strs[3],
		Pool:       strs[4],
	}, nil
}

func (s *Store) SavePrice(ctx context.Context, price models.Price) error {
	body, err := json.Marshal(PriceData{
		Price:     price.Price.String(),
		Timestamp: price.UpdatedAt,
	})
	if err != nil {
		return err
	}

	res := s.client.Set(ctx, assembleGraphPriceKey(price), body, 0)
	if res.Err() != nil {
		return res.Err()
	}

	return nil
}

func (s *Store) LoadPrices(ctx context.Context, blockchain string) ([]models.Price, error) {
	res := []models.Price{}

	keys, err := s.client.Keys(ctx, fmt.Sprintf("%s:%s:*", GraphPrefix, blockchain)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}

	if len(keys) == 0 {
		return nil, nil
	}

	resp, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	for kIdx, val := range resp {
		if val == nil {
			continue
		}

		key := keys[kIdx]
		price, err := disassembleKey(key)
		if err != nil {
			return nil, err
		}

		pd := PriceData{}
		if err := json.Unmarshal([]byte(val.(string)), &pd); err != nil {
			return nil, fmt.Errorf("could not parse value for key %s", key)
		}

		var ok bool
		price.Price, ok = new(big.Float).SetString(pd.Price)
		if !ok {
			return nil, fmt.Errorf("invalid format of price (%s) for key %s", pd.Price, key)
		}
		price.UpdatedAt = pd.Timestamp

		res = append(res, *price)
	}

	return res, nil
}
