package order

import (
	"context"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Update(ctx context.Context, req UpdateOrderRequest) (OrderResponse, error) {
	o, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		return OrderResponse{}, apperror.From(err)
	}
	if o == nil {
		return OrderResponse{}, apperror.From(domainErr.ErrNotFound)
	}

	updated, err := domain.NewOrder(domain.Order{Quantity: req.Quantity, Total: req.Total})
	if err != nil {
		return OrderResponse{}, apperror.From(err)
	}
	o.Quantity = updated.Quantity
	o.Total = updated.Total
	o.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, o); err != nil {
		return OrderResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeOrderUpdated, o))
	return toOutput(o), nil
}
