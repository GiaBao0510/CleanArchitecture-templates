package user

import (
	"context"
	"errors" 

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func (s *Service) Create(ctx context.Context, user CreateUserRequest) ( UserResponse, error) {
	
	// Khởi tạo giá trị
	u, err := domain.NewUser(user.Name, user.Email)
	if err != nil {
		return UserResponse{}, apperror.From(err)
	}
 
	// Thực hiện thêm
	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, shared.ErrAlreadyExists) || errors.Is(err, shared.ErrEmailAlreadyExists) {
			return UserResponse{}, apperror.New(apperror.Conflict, domainErr.ErrEmailIsAlreadyUsed.Error(), err)
		}
		return UserResponse{}, apperror.From(err)
	}

	// phát sự kiện
	s.publish(ctx, domain.NewEvent(domain.EventTypeUserCreated, u))

	// Trả về kết quả
	return toOutput(u), nil
}