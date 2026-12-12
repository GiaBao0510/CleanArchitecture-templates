package redis

import (
	"context"
	"log/slog"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	"github.com/google/uuid"
)

type CachedProductRepository struct {
	next  usecase.Repository
	cache *ProductCache
	log   *slog.Logger
}

func NewCachedProductRepository(next usecase.Repository, cache *ProductCache, log *slog.Logger) *CachedProductRepository {
	return &CachedProductRepository{next: next, cache: cache, log: log}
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
	r.invalidate(ctx, product.ID)
	return nil
}

func (r *CachedProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.next.Delete(ctx, id); err != nil {
		return err
	}

	r.invalidate(ctx, id)
	return nil
}

// Hàm này thực hiện xóa khỏi Cache và đồng thời báo lỗi nếu xóa thất bại
func (r *CachedProductRepository) invalidate(ctx context.Context, id uuid.UUID) {
	if err := r.cache.Delete(ctx, id.String()); err != nil {
		r.log.WarnContext(ctx, "invalidate product cache failed", "id", id, "error", err)
	}
}
