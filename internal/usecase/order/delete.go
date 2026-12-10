package order

import (
	"context"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/google/uuid"
)

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	o, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.From(err)
	}
	if o == nil {
		return apperror.From(domainErr.ErrNotFound)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeOrderDeleted, o))

	return nil
}
