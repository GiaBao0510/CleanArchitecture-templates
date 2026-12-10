package user

import (
	"context"
	"log/slog"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
)

// Service is the use case layer for user management.
type Service struct {
	repo Repository
	publisher EventPublisher
	log *slog.Logger
}

// NewService creates a new instance of the Service with the provided UserRepository and EventPublisher.
func NewService(repo Repository, publisher EventPublisher, log *slog.Logger) *Service {
	return &Service{
		repo: repo,
		publisher: publisher,
		log: log,
	}
}

// publish is a helper method to publish events using the EventPublisher.
func(s *Service) publish( ctx context.Context, event domain.Event) {
	if err := s.publisher.Publish(ctx, event); err != nil {
		s.log.ErrorContext(ctx, "publish domain event failed",
			"event_type", event.Type, "event_id", event.ID, "error", err)
	}
}