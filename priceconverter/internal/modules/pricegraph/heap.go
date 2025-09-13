package pricegraph

import "math/big"

type Node struct {
	Token     string
	Price     *big.Float // Accumulated price (token0 → this token)
	UpdatedAt uint64
}

type MaxHeap []Node

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i].UpdatedAt > h[j].UpdatedAt } // max-heap
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(Node))
}
func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[0 : n-1]
	return item
}
