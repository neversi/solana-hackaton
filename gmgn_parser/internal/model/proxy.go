package model

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Proxy struct {
	// configuration fields
	ID       int
	Addr     string
	Username string
	Password string

	// additional information fields
	Consumer           string
	MaxConnsPerHost    int64
	CountConsumers     int64
	DefaultBanDuration int64
	DisabledUntil      *time.Time
	Provider           string

	mu sync.RWMutex
}

func (p *Proxy) Use() error {
	if !p.IsAvailable() {
		return fmt.Errorf("proxy is unavailable")
	}
	atomic.AddInt64(&p.CountConsumers, 1)

	return nil
}

func (p *Proxy) Release() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if atomic.LoadInt64(&p.CountConsumers) == 0 {
		return fmt.Errorf("proxy is not busy")
	}
	atomic.AddInt64(&p.CountConsumers, -1)

	return nil
}

func (p *Proxy) Ban() {
	p.mu.Lock()
	defer p.mu.Unlock()

	disabledUntil := time.Now().Add(time.Duration(p.DefaultBanDuration) * time.Second)
	p.DisabledUntil = &disabledUntil
	atomic.AddInt64(&p.CountConsumers, -1)
}

func (p *Proxy) IsAvailable() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.DisabledUntil == nil {
		return atomic.LoadInt64(&p.CountConsumers) < p.MaxConnsPerHost
	}

	return p.DisabledUntil.Before(time.Now()) && atomic.LoadInt64(&p.CountConsumers) < p.MaxConnsPerHost
}

func (p *Proxy) IsBanned() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.DisabledUntil == nil {
		return false
	}

	return p.DisabledUntil.After(time.Now())
}

func (p *Proxy) IsFullyUsed(currentConsumers int64) bool {
	return currentConsumers == p.MaxConnsPerHost
}

func (p *Proxy) IsPartiallyUsed(currentConsumers int64) bool {
	return currentConsumers > 0 && currentConsumers < p.MaxConnsPerHost
}

func (p *Proxy) IsNotInUse(currentConsumers int64) bool {
	return currentConsumers == 0
}
