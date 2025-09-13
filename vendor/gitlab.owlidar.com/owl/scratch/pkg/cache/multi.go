package cache

import (
	"context"
)

type Object interface {
	Namespace() string
	Key() string

	Unpack([]byte) error
	Pack() ([]byte, error)
}

type Cacher interface {
	GetObject(context.Context, Object) (bool, error)
	SaveObject(context.Context, Object) (bool, error)
	DeleteObject(context.Context, Object) (bool, error)
}

type MultiCache struct {
	cache Cacher
	next  *MultiCache
}

func NewMultiCache(caches ...Cacher) *MultiCache {
	if len(caches) == 0 {
		return nil
	}

	head := &MultiCache{}
	m := head
	for _, cache := range caches {
		m.cache = cache
		m.next = &MultiCache{}
		m = m.next
	}

	return head
}

func (mc *MultiCache) GetObject(ctx context.Context, obj Object) (bool, error) {
	if mc.cache == nil {
		return false, nil
	}

	ok, err := mc.cache.GetObject(ctx, obj)
	if err != nil {
		return false, err
	}

	if ok {
		return true, err
	}

	if mc.next != nil {
		ok, err := mc.next.GetObject(ctx, obj)
		if err != nil {
			return false, err
		}
		if ok {
			if _, err := mc.cache.SaveObject(ctx, obj); err != nil {
				return false, err
			}
		}
		return ok, err
	}

	return false, nil
}

func (mc *MultiCache) SaveObject(ctx context.Context, obj Object) (bool, error) {
	if mc.cache == nil {
		return false, nil
	}

	ok, err := mc.cache.SaveObject(ctx, obj)
	if err != nil {
		return false, err
	}

	if mc.next != nil {
		return mc.next.SaveObject(ctx, obj)
	}

	return ok, nil
}
func (mc *MultiCache) DeleteObject(ctx context.Context, obj Object) (bool, error) {
	if mc.cache == nil {
		return false, nil
	}

	ok, err := mc.cache.DeleteObject(ctx, obj)
	if err != nil {
		return false, err
	}

	if mc.next != nil {
		return mc.next.DeleteObject(ctx, obj)
	}

	return ok, nil
}
