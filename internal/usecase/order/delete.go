package order

import (
	"context"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/google/uuid"
)

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	o, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return mapError(err)
	}
	if o == nil {
		return mapError(domainErr.ErrNotFound)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return mapError(err)
	}

	event := domain.NewEvent(domain.EventTypeOrderDeleted, o)
	if err := s.publish(ctx, event); err != nil {
		return apperror.New(apperror.Internal, "failed to publish order deleted event", err)
	}
	return nil
}
