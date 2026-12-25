package postgresql

import (
	"context"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/postgres"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	q *queries.Queries
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{q: queries.New(pool)}
}

func (r *OrderRepository) Create(ctx context.Context, u *domain.Order) error {

	return mapError(queriesFor(ctx, r.q).CreateOrder(ctx, queries.CreateOrderParams{
		ID: toPostgresUUID(u.ID), Quantity: int32(u.Quantity), Total: u.Total,
		CreatedAt: toPgtypTimestamptz(u.CreatedAt),
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	}))

}
func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {

	// Convert the UUID to a PostgreSQL-compatible format
	pgID := toPostgresUUID(id)

	// Fetch the Order from the database using the generated SQL query
	row, err := queriesFor(ctx, r.q).GetOrderByID(ctx, pgID)
	if err != nil {
		return nil, mapError(err)
	}

	// Convert the database row to a domain.Order object
	OrderID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.Order{
		ID:        OrderID,
		Quantity:  int(row.Quantity),
		Total:     row.Total,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *OrderRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Order, error) {
	rows, err := queriesFor(ctx, r.q).ListOrders(ctx, queries.ListOrdersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, mapError(err)
	}

	Orders := make([]*domain.Order, 0, len(rows))
	for _, row := range rows {
		OrderID, _ := utils.StringToUUID(row.ID)
		Orders = append(Orders, &domain.Order{
			ID:        OrderID,
			Quantity:  int(row.Quantity),
			Total:     row.Total,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}
	return Orders, nil
}

func (r *OrderRepository) Update(ctx context.Context, u *domain.Order) error {
	id := toPostgresUUID(u.ID)

	n, err := queriesFor(ctx, r.q).UpdateOrder(ctx, queries.UpdateOrderParams{
		ID:        id,
		Quantity:  int32(u.Quantity),
		Total:     u.Total,
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	})
	if err != nil {
		return mapError(err)
	}

	if n == 0 {
		return domainErr.ErrNotFound
	}

	// Update the Order in the database using the generated SQL query
	return nil
}

func (r *OrderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := toPostgresUUID(id)

	n, err := queriesFor(ctx, r.q).DeleteOrder(ctx, pgID)
	if err != nil {
		return mapError(err)
	}

	if n == 0 {
		return domainErr.ErrNotFound
	}

	return nil
}
