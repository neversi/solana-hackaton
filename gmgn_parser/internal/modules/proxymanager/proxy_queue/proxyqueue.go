package proxyqueue

import (
	"sync"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
)

type ProxyNode struct {
	Proxy *model.Proxy
	Next  *ProxyNode
	Prev  *ProxyNode
}

type ProxyQueue struct {
	sync.RWMutex
	head *ProxyNode
	size int64
}

// Enqueue adds proxy to the linkedList
func (pq *ProxyQueue) Enqueue(proxy *model.Proxy) {
	pq.Lock()
	defer pq.Unlock()

	newProxyNode := &ProxyNode{
		Proxy: proxy,
	}

	if pq.head == nil {
		pq.head = newProxyNode
		pq.head.Prev, pq.head.Next = newProxyNode, newProxyNode
		pq.size++

		return
	}

	curr := pq.head
	for curr.Next != pq.head {
		curr = curr.Next
	}

	newProxyNode.Next, curr.Next = pq.head, newProxyNode
	newProxyNode.Prev, pq.head.Prev = curr, newProxyNode
	pq.size++
}

// Peek returns a proxy and increments his consumer's number
func (pq *ProxyQueue) Peek() *model.Proxy {
	pq.Lock()
	defer pq.Unlock()

	if pq.size == 0 {
		return nil
	}

	curr := pq.head
	var peeked *ProxyNode
	for i := 0; int64(i) < pq.size; i++ {
		if curr.Proxy.IsAvailable() {
			peeked = curr
			pq.head = curr.Next
			break
		}

		curr = curr.Next
		pq.head = curr
	}

	if peeked == nil {
		return nil
	}

	_ = peeked.Proxy.Use()

	return peeked.Proxy
}

// List returns a list of all the proxies
func (pq *ProxyQueue) List() []*model.Proxy {
	pq.RLock()
	defer pq.RUnlock()

	var slice []*model.Proxy
	curr := pq.head
	for i := int64(0); i < pq.size; i++ {
		slice = append(slice, curr.Proxy)
		curr = curr.Next
	}

	return slice
}
