package user

import (
	"context"
	"errors"
	"testing"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/google/uuid"
)

type mockRepository struct {
	users map[uuid.UUID]*domain.User
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		users: make(map[uuid.UUID]*domain.User),
	}
}

func (m *mockRepository) Create(
	_ context.Context,
	u *domain.User,
) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockRepository) GetByID(
	_ context.Context, id uuid.UUID,
) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domainErr.ErrNotFound
	}

	return u, nil
}

func (m *mockRepository) GetByEmail(
	_ context.Context, email string,
) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}

	return nil, domainErr.ErrNotFound
}

func (m *mockRepository) List(_ context.Context, _, _ int32) ([]*domain.User, error) {
	result := make([]*domain.User, 0, len(m.users))
	for _, u := range m.users {
		result = append(result, u)
	}

	return result, nil
}

func (m *mockRepository) Update(_ context.Context, u *domain.User) error {
	if _, ok := m.users[u.ID]; !ok {
		return domainErr.ErrNotFound
	}
	m.users[u.ID] = u
	return nil
}

func (m *mockRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.users[id]; !ok {
		return domainErr.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

type mockPublisher struct {
	event []domain.Event
}

func (m *mockPublisher) Publish(
	_ context.Context, event domain.Event,
) error {
	// Thêm sự kiện mới
	m.event = append(m.event, event)
	return nil
}



// Test sự kiện tạo
func TestCreateUser(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateUserRequest
		wantErr error
	}{
		{
			name: "valie user",
			input: CreateUserRequest{
				Name: "Alice", Email: "alice@example.com",
			},
		},
		{
			name: "empty name",
			input: CreateUserRequest{
				Name: "", Email: "alice@example.com",
			},
			wantErr: domainErr.ErrInvalidName,
		},
		{
			name: "invalid email",
			input: CreateUserRequest{
				Name: "Alice", Email: "invalid-email",
			},
			wantErr: domainErr.ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockRepository()
			publisher := &mockPublisher{}
			service := NewService(repo, publisher)

			input := & CreateUserRequest{
				Name: tt.input.Name,
				Email: tt.input.Email,
			}
			output, err := service.Create(
				context.Background(), input,
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v",
						tt.wantErr, err,)
				}
				if len(publisher.event) != 0 {
					t.Fatal("invalid user must not publish event")
				}
				return
			}

			// Báo lỗi khi tạo đối tượng
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Lỗi khi tạo đối tượng không thành công
			if output.ID.String() == ""{
				t.Fatal("expected generated user ID")
			}

			if len(publisher.event) != 1 {
				t.Fatalf("expected 1 event, got %d",
					len(publisher.event),)
			} 

			if publisher.event[0].Type != string(domain.EventTypeUserCreated) {
				t.Fatal("expected UserCreated event")
			}
		})
	}
}
