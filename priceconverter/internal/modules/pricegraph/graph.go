package pricegraph

import (
	"container/heap"
	"context"
	"math/big"
	"sync"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
)

type Store interface {
	SavePrice(ctx context.Context, price models.Price) error
	LoadPrices(ctx context.Context, blockchain string) ([]models.Price, error)
}

type MockStore struct{}

func (ms *MockStore) SavePrice(ctx context.Context, price models.Price) error {
	return nil
}

func (ms *MockStore) LoadPrices(ctx context.Context, blockchain string) ([]models.Price, error) {
	return nil, nil
}

type Prices []struct {
	Price     *big.Float
	UpdatedAt uint64
}

func (p Prices) GetNearestPrice(timestamp uint64) (*big.Float, uint64, bool) {
	if len(p) == 0 {
		return nil, 0, false
	}

	var nearest *big.Float
	var nearestTimestamp uint64
	for _, price := range p {
		if price.UpdatedAt <= timestamp {
			if nearest == nil || price.UpdatedAt > nearestTimestamp {
				nearest = price.Price
				nearestTimestamp = price.UpdatedAt
			}
		}
	}

	if nearest == nil {
		return nil, 0, false
	}
	return nearest, nearestTimestamp, true
}

type Edge struct {
	To     string
	Prices Prices
	Pool   string
}

type Graph struct {
	s         Store
	TrimLimit int

	mu  sync.RWMutex
	adj map[string]map[string][]Edge // from,to
}

func NewGraph(s Store, trimLimit int) *Graph {
	return &Graph{
		s:         s,
		adj:       map[string]map[string][]Edge{},
		TrimLimit: trimLimit,
	}
}

var one = big.NewFloat(1)

func (g *Graph) LoadEdges(ctx context.Context, blockchain string) error {
	prices, err := g.s.LoadPrices(ctx, blockchain)
	if err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	for _, price := range prices {
		if err := g.addEdge(ctx, price, false); err != nil {
			return err
		}
	}

	return nil
}

func (g *Graph) AddEdge(ctx context.Context, price models.Price) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.addEdge(ctx, price, true)
}

func (g *Graph) addEdge(ctx context.Context, price models.Price, toCache bool) error {
	if g.adj[price.Token0] == nil {
		g.adj[price.Token0] = make(map[string][]Edge)
	}
	if g.adj[price.Token1] == nil {
		g.adj[price.Token1] = make(map[string][]Edge)
	}

	insertOrUpdate := func(from, to string, fp *big.Float) {
		edges := g.adj[from][to]
		found := false
		for i := range edges {
			if edges[i].Pool == price.Pool {
				if len(edges[i].Prices) >= g.TrimLimit {
					edges[i].Prices = edges[i].Prices[1:]
				}
				edges[i].Prices = append(edges[i].Prices, struct {
					Price     *big.Float
					UpdatedAt uint64
				}{
					Price:     new(big.Float).Copy(fp),
					UpdatedAt: price.UpdatedAt,
				})
				found = true
				break
			}
		}
		if !found {
			g.adj[from][to] = append(edges, Edge{
				To: to,
				Prices: Prices{{
					Price:     new(big.Float).Copy(fp),
					UpdatedAt: price.UpdatedAt,
				}},
				Pool: price.Pool,
			})
		}
	}

	insertOrUpdate(price.Token0, price.Token1, price.Price)

	inversed := new(big.Float).Quo(one, price.Price)
	insertOrUpdate(price.Token1, price.Token0, inversed)

	if toCache {
		if err := g.s.SavePrice(ctx, price); err != nil {
			return err
		}
	}

	return nil
}

// FindBestPrice finds best price through several pools by the latest timestamp
// TODO make by the most liquidity - to get more precise prices
func (g *Graph) FindBestPrice(from, to string, timestamp uint64) (*big.Float, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	visited := map[string]bool{}
	pq := &MaxHeap{}
	heap.Init(pq)
	heap.Push(pq, Node{Token: from, Price: big.NewFloat(1)})

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(Node)
		if visited[curr.Token] {
			continue
		}
		visited[curr.Token] = true

		if curr.Token == to {
			return curr.Price, true
		}

		for neighbor, edges := range g.adj[curr.Token] {
			if visited[neighbor] {
				continue
			}

			var bestPrice *big.Float
			var updatedAt uint64
			for _, edge := range edges {
				if price, update, ok := edge.Prices.GetNearestPrice(timestamp); ok {
					bestPrice = price
					updatedAt = update
					break
				}
			}

			if bestPrice != nil {
				heap.Push(pq, Node{
					Token:     neighbor,
					Price:     new(big.Float).Mul(curr.Price, bestPrice),
					UpdatedAt: updatedAt,
				})
			}
		}
	}

	return big.NewFloat(0), false
}
