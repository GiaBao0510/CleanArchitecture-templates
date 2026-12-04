package order

import (
	"context"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Update(ctx context.Context, req UpdateOrderRequest) (OrderResponse, error) {
	o, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		return OrderResponse{}, mapError(err)
	}
	if o == nil {
		return OrderResponse{}, mapError(domainErr.ErrNotFound)
	}

	updated, err := domain.NewOrder(domain.Order{Quantity: req.Quantity, Total: req.Total})
	if err != nil {
		return OrderResponse{}, mapError(err)
	}
	o.Quantity = updated.Quantity
	o.Total = updated.Total
	o.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, o); err != nil {
		return OrderResponse{}, mapError(err)
	}

	event := domain.NewEvent(domain.EventTypeOrderUpdated, o)
	if err := s.publish(ctx, event); err != nil {
		return OrderResponse{}, apperror.New(apperror.Internal, "failed to publish order updated event", err)
	}

	return toOutput(o), nil
}
