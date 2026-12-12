package product

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, in CreateProductRequest) (ProductResponse, error) {

	p, err := domain.NewProduct(in.Name, in.Price)
	if err != nil {
		return ProductResponse{}, apperror.From(err)
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return ProductResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeProductCreated, p))

	return toOutput(p), nil
}
