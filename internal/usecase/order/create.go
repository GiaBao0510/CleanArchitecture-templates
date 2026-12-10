package order

import (
	"context"
	"errors"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, input *domain.Order) (OrderResponse, error) {
	if input == nil {
		return OrderResponse{}, apperror.New(apperror.BadRequest, "order is required", errors.New("nil order"))
	}

	o, err := domain.NewOrder(*input)
	if err != nil {
		return OrderResponse{}, apperror.From(err)
	}

	if err := s.repo.Create(ctx, o); err != nil {
		return OrderResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeOrderCreated, o))

	return toOutput(o), nil
}
