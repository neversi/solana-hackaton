package bitcoin

import (
	"context"
	"sync"
	"time"
)

type MemPoolTrxCache struct {
	cache       map[string]time.Time
	mu          sync.RWMutex
	tickerDelay time.Duration
}

func NewMemPoolTrxCache(ctx context.Context, tickerDelay time.Duration) *MemPoolTrxCache {
	memPoolTrxCache := &MemPoolTrxCache{
		cache:       make(map[string]time.Time),
		tickerDelay: tickerDelay,
	}
	go memPoolTrxCache.CleanupOldTransactions(ctx)
	return memPoolTrxCache
}

func (c *MemPoolTrxCache) IsDuplicate(tx string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, exists := c.cache[tx]
	return exists
}

func (c *MemPoolTrxCache) AddTransaction(tx string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.cache[tx]; !exists {
		c.cache[tx] = time.Now()
		return true
	}

	return false
}

func (c *MemPoolTrxCache) CleanupOldTransactions(ctx context.Context) {
	ticker := time.NewTicker(c.tickerDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()

			for hash, timestamp := range c.cache {
				if time.Since(timestamp) > c.tickerDelay {
					delete(c.cache, hash)
				}
			}
			c.mu.Unlock()
		}
	}
}
