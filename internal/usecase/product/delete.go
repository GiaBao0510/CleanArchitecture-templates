package product

import (
	"context"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/google/uuid"
)

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.From(err)
	}
	if p == nil {
		return apperror.From(domainErr.ErrNotFound)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeProductDeleted, p))
	return nil
}
