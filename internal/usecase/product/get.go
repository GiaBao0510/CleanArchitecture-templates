package product

import (
	"context"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/google/uuid"
)

func (s *Service) Get(ctx context.Context, id uuid.UUID) (ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ProductResponse{}, apperror.From(err)
	}
	if p == nil {
		return ProductResponse{}, apperror.From(domainErr.ErrNotFound)
	}

	return toOutput(p), nil
}
