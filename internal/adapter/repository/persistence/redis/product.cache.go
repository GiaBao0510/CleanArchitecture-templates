package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	goredis "github.com/redis/go-redis/v9"
)

type ProductCache struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewProductCache(client *goredis.Client, ttl time.Duration) *ProductCache {
	return &ProductCache{client: client, ttl: ttl}
}

const productCacheKeyPrefix = "product:id:"

func (c *ProductCache) Get(ctx context.Context, id string) (*domain.Product, error) {
	data, err := c.client.Get(ctx, productCacheKeyPrefix+id).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, domainErr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var product domain.Product
	if err := json.Unmarshal(data, &product); err != nil {
		return nil, err
	}
	return &product, nil
}

func (c *ProductCache) Set(ctx context.Context, product *domain.Product) error {
	data, err := json.Marshal(product)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, productCacheKeyPrefix+product.ID.String(), data, c.ttl).Err()
}

func (c *ProductCache) Delete(ctx context.Context, id string) error {
	return c.client.Del(ctx, productCacheKeyPrefix+id).Err()
}
