package order

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
)

func (s *Service) List(ctx context.Context, req ListOrderRequest) ([]*domain.Order, error) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	return s.repo.List(ctx, req.Limit, req.Offset)
}
