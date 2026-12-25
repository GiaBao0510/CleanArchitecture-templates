package order

import (
	"context"
	"log/slog"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/google/uuid"
)

type IOrderService interface {
	Create(ctx context.Context, in CreateOrderRequest) (OrderResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) (OrderResponse, error)
	List(ctx context.Context, req ListOrderRequest) (ListOrderResponse, error)
	Update(ctx context.Context, req UpdateOrderRequest) (OrderResponse, error)
	publish(ctx context.Context, event domain.Event)
}

type Service struct {
	repo      Repository
	publisher EventPublisher
	log       *slog.Logger
}

func NewService(repo Repository, publisher EventPublisher, log *slog.Logger) IOrderService {
	return &Service{repo: repo, publisher: publisher, log: log}
}

func (s *Service) publish(ctx context.Context, event domain.Event) {
	if err := s.publisher.Publish(ctx, event); err != nil {
		s.log.ErrorContext(ctx, "publish domain event failed",
			"event_type", event.Type, "event_id", event.ID, "error", err)
	}
}
