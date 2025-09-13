package cache

import "context"

const (
	erc_weth_usdt_key = "ERC_WETH_USDT"
)

func (s *Store) GetERC_WETH_USDT(ctx context.Context) (uint64, error) {
	return s.client.Get(ctx, erc_weth_usdt_key).Uint64()
}

func (s *Store) SetERC_WETH_USDT(ctx context.Context, amount uint64) error {
	return s.client.Set(ctx, erc_weth_usdt_key, amount, s.cfg.ErcPriceCacheDuration).Err()
}
