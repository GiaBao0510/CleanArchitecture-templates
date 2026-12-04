package product

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, u *domain.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, limit, offset int32) ([]*domain.Product, error)
	Update(ctx context.Context, u *domain.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}
