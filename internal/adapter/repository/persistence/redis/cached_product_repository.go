package redis

import (
	"context"
	"errors"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	"github.com/google/uuid"
)

type CachedProductRepository struct {
	next  usecase.Repository
	cache *ProductCache
}

func NewCachedProductRepository(next usecase.Repository, cache *ProductCache) *CachedProductRepository {
	return &CachedProductRepository{next: next, cache: cache}
}

func (r *CachedProductRepository) Create(ctx context.Context, product *domain.Product) error {
	return r.next.Create(ctx, product)
}

func (r *CachedProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	product, err := r.cache.Get(ctx, id.String())
	if err == nil {
		return product, nil
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	product, err = r.next.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	_ = r.cache.Set(ctx, product)
	return product, nil
}

func (r *CachedProductRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Product, error) {
	return r.next.List(ctx, limit, offset)
}

func (r *CachedProductRepository) Update(ctx context.Context, product *domain.Product) error {
	if err := r.next.Update(ctx, product); err != nil {
		return err
	}
	return r.cache.Delete(ctx, product.ID.String())
}

func (r *CachedProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.next.Delete(ctx, id); err != nil {
		return err
	}

	err := r.cache.Delete(ctx, id.String())
	if errors.Is(err, domainErr.ErrNotFound) {
		return nil
	}
	return err
}
