package product

import (
	"context"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Update(ctx context.Context, req UpdateProductRequest) (ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		return ProductResponse{}, apperror.From(err)
	}
	if p == nil {
		return ProductResponse{}, apperror.From(domainErr.ErrNotFound)
	}

	updated, err := domain.NewProduct(domain.Product{Name: req.Name, Price: req.Price})
	if err != nil {
		return ProductResponse{}, apperror.From(err)
	}
	p.Name = updated.Name
	p.Price = updated.Price
	p.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, p); err != nil {
		return ProductResponse{}, apperror.From(err)
	}

	s.publish(ctx, domain.NewEvent(domain.EventTypeProductUpdated, p))

	return toOutput(p), nil
}
