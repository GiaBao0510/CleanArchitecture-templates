package user

import (
	"context"

	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
	"github.com/google/uuid"
)

type UserService interface {
	Create(ctx context.Context, in usecase.CreateUserRequest) (usecase.UserResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (usecase.UserResponse, error)
	List(ctx context.Context, limit, offset int32) (usecase.ListUserResponse, error)
	Update(ctx context.Context, in usecase.CreateUserRequest) (usecase.UserResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type HandlerTest struct {
	service UserService
}

func NewHandlerTest(svc UserService) *Handler {
	return &HandlerTest{
		service: svc,
	}
}
