package order

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, in CreateOrderRequest) (OrderResponse, error) {

	o, err := domain.NewOrder(in.Quantity, in.Total)
	if err != nil {
		return OrderResponse{}, apperror.From(err)
	}

	if err := s.repo.Create(ctx, o); err != nil {
		return OrderResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeOrderCreated, o))

	return toOutput(o), nil
}
