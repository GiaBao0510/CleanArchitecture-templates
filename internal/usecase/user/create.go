package user

import (
	"context"
	"errors"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, user CreateUserRequest) ( UserResponse, error) {
	
	// Khởi tạo giá trị
	u, err := domain.NewUser(user.Name, user.Email)
	if err != nil {
		return UserResponse{}, mapError(err)
	}
 
	// Thực hiện thêm
	if err := s.repo.Create(ctx, &user); err != nil {
		if errors.Is(err, shared.ErrAlreadyExists) || errors.Is(err, shared.ErrEmailAlreadyExists) {
			return UserResponse{}, apperror.New(apperror.Conflict, "Email đã tồn tại", err)
		}
		return UserResponse{}, mapError(err)
	}

	// phát sự kiện
	event := domain.NewEvent(domain.EventTypeUserCreated, u)
	if err := s.publisher.Publish(ctx, event); err != nil {
		return UserResponse{}, mapError(err)
	}

	// Trả về kết quả
	return toOutput(u), nil
}