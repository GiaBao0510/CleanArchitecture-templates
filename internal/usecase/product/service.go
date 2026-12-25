package product

import (
	"context"
	"log/slog"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/google/uuid"
)

type IProductService interface {
	Create(ctx context.Context, in CreateProductRequest) (ProductResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) (ProductResponse, error)
	List(ctx context.Context, req ListProductRequest) (ListProductResponse, error)
	Update(ctx context.Context, req UpdateProductRequest) (ProductResponse, error)
	publish(ctx context.Context, event domain.Event)
}

type Service struct {
	repo      Repository
	publisher EventPublisher
	log       *slog.Logger
}

func NewService(repo Repository, publisher EventPublisher, log *slog.Logger) IProductService {
	return &Service{repo: repo, publisher: publisher, log: log}
}
func (s *Service) publish(ctx context.Context, event domain.Event) {
	if err := s.publisher.Publish(ctx, event); err != nil {
		s.log.ErrorContext(ctx, "publish domain event failed",
			"event_type", event.Type, "event_id", event.ID, "error", err)
	}
}
