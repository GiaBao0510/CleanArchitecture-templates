package order

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, u *domain.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context, limit, offset int32) ([]*domain.Order, error)
	Update(ctx context.Context, u *domain.Order) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}
