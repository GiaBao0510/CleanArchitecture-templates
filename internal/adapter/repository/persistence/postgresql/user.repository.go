package postgresql

import (
	"context"
	"fmt"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/postgres"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	q *queries.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{q: queries.New(pool)}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {

	return mapError(r.q.CreateUser(ctx, queries.CreateUserParams{
		ID:        toPostgresUUID(u.ID),
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: toPgtypTimestamptz(u.CreatedAt),
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	}))

}
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {

	// Convert the UUID to a PostgreSQL-compatible format
	pgID := toPostgresUUID(id)

	// Fetch the user from the database using the generated SQL query
	row, err := queriesFor(ctx, r.q).GetUserByID(ctx, pgID)
	if err != nil {
		return nil, mapError(err)
	}

	// Convert the database row to a domain.User object
	userID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:        userID,
		Name:      row.Name,
		Email:     row.Email,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := queriesFor(ctx, r.q).GetUserByEmail(ctx, email)
	if err != nil {
		return nil, mapError(err)
	}

	userID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:        userID,
		Name:      row.Name,
		Email:     row.Email,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]*domain.User, error) {
	rows, err := queriesFor(ctx, r.q).ListUsers(ctx, queries.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, mapError(err)
	}

	users := make([]*domain.User, 0, len(rows))
	for _, row := range rows {
		userID, err := utils.StringToUUID(row.ID)
		if err != nil {
			return nil, fmt.Errorf("parse user id %q: %w", row.ID, err)
		}

		users = append(users, &domain.User{
			ID:        userID,
			Name:      row.Name,
			Email:     row.Email,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}
	return users, nil
}

func (r *UserRepository) Update(ctx context.Context, u *domain.User) error {
	id := toPostgresUUID(u.ID)

	n, err := queriesFor(ctx, r.q).UpdateUser(ctx, queries.UpdateUserParams{
		ID:        id,
		Name:      u.Name,
		Email:     u.Email,
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	})
	if err != nil {
		return mapError(err)
	}

	if n == 0 {
		return shared.ErrNotFound
	}

	// Update the user in the database using the generated SQL query
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := toPostgresUUID(id)

	n, err := queriesFor(ctx, r.q).DeleteUser(ctx, pgID)
	if err != nil {
		return mapError(err)
	}

	if n == 0 {
		return shared.ErrNotFound
	}

	return nil
}
