package order

import (
	"context"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/google/uuid"
)

func (s *Service) Get(ctx context.Context, id uuid.UUID) (OrderResponse, error) {
	o, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return OrderResponse{}, mapError(err)
	}
	if o == nil {
		return OrderResponse{}, mapError(domainErr.ErrNotFound)
	}

	return toOutput(o), nil
}
