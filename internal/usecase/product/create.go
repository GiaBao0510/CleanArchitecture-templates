package product

import (
	"context"
	"errors"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, input *domain.Product) (ProductResponse, error) {
	if input == nil {
		return ProductResponse{}, apperror.New(apperror.BadRequest, "product is required", errors.New("nil product"))
	}

	p, err := domain.NewProduct(*input)
	if err != nil {
		return ProductResponse{}, mapError(err)
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return ProductResponse{}, mapError(err)
	}

	event := domain.NewEvent(domain.EventTypeProductCreated, p)
	if err := s.publish(ctx, event); err != nil {
		return ProductResponse{}, apperror.New(apperror.Internal, "failed to publish product created event", err)
	}

	return toOutput(p), nil
}
