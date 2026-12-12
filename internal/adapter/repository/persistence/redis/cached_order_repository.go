package redis

import (
	"context"
	"log/slog"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	"github.com/google/uuid"
)

type CachedOrderRepository struct {
	next  usecase.Repository
	cache *OrderCache
	log *slog.Logger
}

func NewCachedOrderRepository(next usecase.Repository, cache *OrderCache, log *slog.Logger) *CachedOrderRepository {
	return &CachedOrderRepository{next: next, cache: cache, log: log}
}

func (r *CachedOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	return r.next.Create(ctx, order)
}

func (r *CachedOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	order, err := r.cache.Get(ctx, id.String())
	if err == nil {
		return order, nil
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	order, err = r.next.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	_ = r.cache.Set(ctx, order)
	return order, nil
}

func (r *CachedOrderRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Order, error) {
	return r.next.List(ctx, limit, offset)
}

func (r *CachedOrderRepository) Update(ctx context.Context, order *domain.Order) error {
	if err := r.next.Update(ctx, order); err != nil {
		return err
	}
	r.invalidate(ctx, order.ID)
	return nil
}

func (r *CachedOrderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.next.Delete(ctx, id); err != nil {
		return err
	}

	r.invalidate(ctx, id)
	return nil
}

// Hàm này thực hiện xóa khỏi Cache và đồng thời báo lỗi nếu xóa thất bại
func(r *CachedOrderRepository) invalidate(ctx context.Context, id uuid.UUID) {
	if err := r.cache.Delete(ctx, id.String()); err != nil {
		r.log.WarnContext(ctx, "invalidate order cache failed", "id", id, "error", err)
	}
}