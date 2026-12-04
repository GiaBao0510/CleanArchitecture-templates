package product

import (
	"context"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Update(ctx context.Context, req UpdateProductRequest) (ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		return ProductResponse{}, mapError(err)
	}
	if p == nil {
		return ProductResponse{}, mapError(domainErr.ErrNotFound)
	}

	updated, err := domain.NewProduct(domain.Product{Name: req.Name, Price: req.Price})
	if err != nil {
		return ProductResponse{}, mapError(err)
	}
	p.Name = updated.Name
	p.Price = updated.Price
	p.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, p); err != nil {
		return ProductResponse{}, mapError(err)
	}

	event := domain.NewEvent(domain.EventTypeProductUpdated, p)
	if err := s.publish(ctx, event); err != nil {
		return ProductResponse{}, apperror.New(apperror.Internal, "failed to publish product updated event", err)
	}

	return toOutput(p), nil
}
