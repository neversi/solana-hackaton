package proxymanager

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	proxyqueue "github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/proxymanager/proxy_queue"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const (
	consumer = "gmgn_parser"
	provider = "proxyline"
)

type Store interface {
	GetProxies(ctx context.Context, consumer, provider string) ([]*model.Proxy, error)
}

type ProxyManager struct {
	logger scratchLogger.Logger
	queue  proxyqueue.ProxyQueue
	db     Store // TODO: нужно будет добавить инвалидацию проксей
}

func New(ctx context.Context, logger scratchLogger.Logger, db Store) (*ProxyManager, error) {
	const fn = "New"

	pm := &ProxyManager{
		logger: logger,
		queue:  proxyqueue.ProxyQueue{},
		db:     db,
	}

	err := pm.dumpProxies(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", fn, err)
	}

	return pm, nil
}

func (p *ProxyManager) dumpProxies(ctx context.Context) error {
	const fn = "dumpProxies"

	proxies, err := p.db.GetProxies(ctx, consumer, provider)
	if err != nil {
		return fmt.Errorf("%s : %w", fn, err)
	}

	for _, proxy := range proxies {
		p.queue.Enqueue(proxy)
	}

	return nil
}

// GetProxy returns an available proxy. Returns nil if there are not any available proxy.
func (p *ProxyManager) GetProxy(_ context.Context) *model.Proxy {
	return p.queue.Peek()
}

// ReleaseProxy releases a proxy. Returns an error if this proxy isn't busy.
func (p *ProxyManager) ReleaseProxy(_ context.Context, proxy *model.Proxy) error {
	const fn = "ReleaseProxy"

	err := proxy.Release()
	if err != nil {
		return fmt.Errorf("%s : %w", fn, err)
	}

	return nil
}

func (p *ProxyManager) BanProxy(_ context.Context, proxy *model.Proxy) {
	const fn = "BanProxy"

	proxy.Ban()
}
