package user

import (
	"context"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, user CreateUserRequest) ( UserResponse, error) {
	
	// Khởi tạo giá trị
	u, err := domain.NewUser(user.Name, user.Email)
	if err != nil {
		return UserResponse{}, apperror.From(err)
	}
 
	// Thực hiện thêm
	if err := s.repo.Create(ctx, &user); err != nil {
		return UserResponse{}, apperror.From(err)
	}

	// phát sự kiện
	event := domain.NewEvent(domain.EventTypeUserCreated, u)
	if err := s.publisher.Publish(ctx, event); err != nil {
		return UserResponse{}, apperror.From(err)
	}

	// Trả về kết quả
	return toOutput(u), nil
}