//go:build integration

package integration

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	repository "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/postgresql"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/test/testutil"
	"github.com/GiaBao0510/CleanArchitecture-templates/test/testutil/repocontract"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresUserRepository(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	// Khởi tạo DB
	container, err := testutil.StartPostgres(ctx)
	if err != nil {
		t.Fatalf("start container: %v", err)
	}
	defer container.Close(context.Background())

	// Thiết lập kết nối đồng thời
	pool, err := pgxpool.New(ctx, container.DSN)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	// Chạy migration THẬT để schema luôn giống production.
	schema, err := os.ReadFile("../../db/migrations/postgres/000001_create_users.down.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	repocontract.RunUserRepository(t, func(t *testing.T) user.Repository{
		if _, err := pool.Exec(ctx, "TRUNCATE TABLE users"); err != nil {
			t.Fatal(err)
		}

		return repository.NewUserRepository(pool)
	})

	// Minimal schema for this repository test.
	// Full migration testing should run actual migration files.
	_, err = pool.Exec(ctx, `
		CREATE TABLE user(
			id UUID PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		)	
	`)
	if err != nil {
		t.Fatalf("create schema: %v", err)
	}

	repo := repository.NewUserRepository(pool)

	// thiết lập đầu vào
	u, err := domain.NewUser("Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("create domain user: %v", err)
	}

	// Tạo đối tượng vào trong database
	t.Run("create", func(t *testing.T) {
		if err := repo.Create(ctx, u); err != nil {
			t.Fatalf("create user: %v", err)
		}
	})

	// Tìm dựa trên ID và email
	t.Run("get by ID", func(t *testing.T) {
		found, err := repo.GetByID(ctx, u.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if found.Email != u.Email {
			t.Fatalf(
				"expected %s, got %s",
				u.Email, found.Email,
			)
		}
	})

	t.Run("duplicate email", func(t *testing.T) {
		duplicate, err := domain.NewUser("Another Alice", "alice@example.com")
		if err != nil {
			t.Fatal(err)
		}

		err = repo.Create(ctx, duplicate)
		if !errors.Is(err, domainErr.ErrDuplicate) {
			t.Fatalf(
				"expected ErrEmailExists, got %v", err,
			)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if err := repo.Delete(ctx, u.ID); err != nil {
			t.Fatalf("delete user: %v", err)
		}

		// Kiểm tra lại 1 lần nữa xem có tồn tại sau khi xóa không
		_, err := repo.GetByID(ctx, u.ID)
		if !errors.Is(err, domainErr.ErrNotFound) {
			t.Fatalf(
				"expected ErrNotFound, got %v", err,
			)
		}
	})
}
