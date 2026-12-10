package user

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/google/uuid"
)

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {

	// Lấy thông tin người dùng từ repository
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.From(err)
	}

	// Xóa người dùng trong repository
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.From(err)
	}

	// phát sự kiện
	s.publish(ctx, domain.NewEvent(domain.EventTypeUserDeleted, u))
	return nil
}
