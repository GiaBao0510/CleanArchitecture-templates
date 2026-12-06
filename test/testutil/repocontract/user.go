package repocontract

import (
	"context"
	"errors"
	"testing"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
	"github.com/google/uuid"
)

func RunUserRepository(t *testing.T, newRepo func(t *testing.T) user.Repository){
	ctx := context.Background()

	t.Run("Create giữ nguyên ID của entity", func(t *testing.T) {
		repo := newRepo(t)
		u, _ := domain.NewUser("Alice", "alice@example.com")
		want := u.ID
		if err := repo.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		if u.ID != want {
			t.Fatalf("repository đổi ID: want %s, got %s", want, u.ID)
		}
		if _, err := repo.GetByID(ctx, want); err != nil {
			t.Fatalf("không tìm lại được bằng ID của entity: %v", err)
		}
	})

	t.Run("List không trả phần tử nil", func(t *testing.T) {
		repo := newRepo(t)
		for _, e := range []string{"a@example.com", "b@example.com"} {
			u, _ := domain.NewUser("User", e)
			if err := repo.Create(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		got, err := repo.List(ctx, 10, 0)
		if err != nil || len(got) != 2 {
			t.Fatalf("want 2 users, got %d (err=%v)", len(got), err)
		}
		for i, u := range got {
			if u == nil {
				t.Fatalf("phần tử %d là nil", i)
			}
		}
	})

	t.Run("Email trùng trả ErrAlreadyExists", func(t *testing.T) {
		repo := newRepo(t)
		u1, _ := domain.NewUser("A", "dup@example.com")
		u2, _ := domain.NewUser("B", "dup@example.com")
		_ = repo.Create(ctx, u1)
		if err := repo.Create(ctx, u2); !errors.Is(err, shared.ErrAlreadyExists) {
			t.Fatalf("want ErrAlreadyExists, got %v", err)
		}
	})

	t.Run("GetByID không tồn tại trả ErrNotFound", func(t *testing.T) {
		if _, err := newRepo(t).GetByID(ctx, uuid.New()); !errors.Is(err, shared.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}