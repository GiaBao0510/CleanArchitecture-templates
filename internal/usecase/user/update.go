package user

import (
	"context"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Update(ctx context.Context, res UpdateUserRequest) (UserResponse, error) {
	
	// Lấy thông tin người dùng từ repository
	u, err := s.repo.GetByID(ctx, res.ID)
	if err != nil {
		return UserResponse{}, apperror.From(err)
	}

	// Kiểm tra định dạng thông tin người dùng
	if err := u.Update(res.Name, res.Email); err != nil {
		return UserResponse{}, apperror.From(err)
	}

	// Cập nhật thông tin người dùng trong repository
	if err := s.repo.Update(ctx, u); err != nil {
		return UserResponse{}, apperror.From(err)
	}

	// Phát sự kiện
	s.publish(ctx, domain.NewEvent(domain.EventTypeUserUpdated, u))

	// Trả về kết quả
	return toOutput(u), nil
}