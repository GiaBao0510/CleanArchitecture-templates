package product

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
)

type Service struct {
	repo      Repository
	publisher EventPublisher
}

func NewService(repo Repository, publisher EventPublisher) *Service {
	return &Service{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *Service) publish(ctx context.Context, event domain.Event) error {
	return s.publisher.Publish(ctx, event)
}
