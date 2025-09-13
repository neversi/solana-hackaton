package credis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
)

type Config struct {
	Address  string
	User     string
	Password string
}

type Cache struct {
	cli *redis.Client
}

func NewRedisCache(cfg Config) (*Cache, error) {
	cli := redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Username: cfg.User,
		Password: cfg.Password,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if res := cli.Ping(ctx); res.Err() != nil {
		return nil, res.Err()
	}

	return &Cache{
		cli: cli,
	}, nil
}

func (c *Cache) GetObject(ctx context.Context, obj cache.Object) (bool, error) {
	res := c.cli.Get(ctx, obj.Namespace()+":"+obj.Key())
	if res.Err() == redis.Nil {
		return false, nil
	} else if res.Err() != nil {
		return false, res.Err()
	}

	value, err := res.Bytes()
	if err != nil {
		return false, err
	}

	if err := obj.Unpack(value); err != nil {
		return false, err
	}

	return true, nil
}

func (c *Cache) SaveObject(ctx context.Context, obj cache.Object) (bool, error) {
	body, err := obj.Pack()
	if err != nil {
		return false, err
	}

	res := c.cli.Set(ctx, obj.Namespace()+":"+obj.Key(), body, 0)
	if res.Err() != nil {
		return false, res.Err()
	}

	return true, nil
}

func (c *Cache) DeleteObject(ctx context.Context, obj cache.Object) (bool, error) {
	res := c.cli.Del(ctx, obj.Namespace()+":"+obj.Key())
	if res.Err() != nil {
		return false, res.Err()
	}

	val, err := res.Uint64()
	if err != nil {
		return false, nil
	}

	return val == 1, nil
}
