package lru

import (
	"context"

	hlru "github.com/hashicorp/golang-lru/v2"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
)

var _ cache.Cacher = (*Cache)(nil)

type Cache struct {
	c *hlru.Cache[string, []byte]
}

func NewLRUCache(size int) (*Cache, error) {
	l, err := hlru.New[string, []byte](size)
	if err != nil {
		return nil, err
	}

	return &Cache{
		c: l,
	}, nil
}

func (c *Cache) GetObject(_ context.Context, obj cache.Object) (bool, error) {
	value, ok := c.c.Get(obj.Namespace() + ":" + obj.Key())

	if !ok {
		return false, nil
	}

	if err := obj.Unpack(value); err != nil {
		return false, err
	}

	return true, nil
}

func (c *Cache) SaveObject(_ context.Context, obj cache.Object) (bool, error) {
	body, err := obj.Pack()
	if err != nil {
		return false, err
	}
	_ = c.c.Add(obj.Namespace()+":"+obj.Key(), body)

	return true, nil
}

func (c *Cache) DeleteObject(_ context.Context, obj cache.Object) (bool, error) {
	value, ok := c.c.Get(obj.Namespace() + ":" + obj.Key())

	if !ok {
		return false, nil
	}

	if err := obj.Unpack(value); err != nil {
		return false, err
	}

	return true, nil
}
