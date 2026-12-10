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
		return ProductResponse{}, apperror.From(err)
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return ProductResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeProductCreated, p))

	return toOutput(p), nil
}
