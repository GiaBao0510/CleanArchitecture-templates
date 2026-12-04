package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	goredis "github.com/redis/go-redis/v9"
)

type OrderCache struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewOrderCache(client *goredis.Client, ttl time.Duration) *OrderCache {
	return &OrderCache{client: client, ttl: ttl}
}

const orderCacheKeyPrefix = "order:id:"

func (c *OrderCache) Get(ctx context.Context, id string) (*domain.Order, error) {
	data, err := c.client.Get(ctx, orderCacheKeyPrefix+id).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, domainErr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var order domain.Order
	if err := json.Unmarshal(data, &order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (c *OrderCache) Set(ctx context.Context, order *domain.Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, orderCacheKeyPrefix+order.ID.String(), data, c.ttl).Err()
}

func (c *OrderCache) Delete(ctx context.Context, id string) error {
	return c.client.Del(ctx, orderCacheKeyPrefix+id).Err()
}
