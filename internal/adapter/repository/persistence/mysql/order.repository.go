package mysql


import (
	"context"
	"database/sql"
	"errors"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/mysql"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
	"github.com/google/uuid"
)

type OrderRepository struct {
	q *queries.Queries
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{q: queries.New(db)}
}

func (r *OrderRepository) Create(ctx context.Context, p *domain.Order) error {
	return mapError(r.q.CreateOrder(ctx, queries.CreateOrderParams{
		ID: uuid.NewString(), Quantity: int32(p.Quantity), Total: p.Total, 
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}))
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	ID := id.String()

	row, err := r.q.GetOrderByID(ctx, ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainErr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	OrderID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.Order{
		ID: OrderID, Quantity: int(row.Quantity), Total: row.Total,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *OrderRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Order, error){
	rows, err := r.q.ListOrders(ctx, queries.ListOrdersParams{
		Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	Orders := make([]*domain.Order, 0, len(rows))
	for _, row := range rows {
		OrderID, err := utils.StringToUUID(row.ID)
		if err != nil {
			return nil, err
		}
		Orders = append(Orders, &domain.Order{
			ID: OrderID, Quantity: int(row.Quantity), Total: row.Total,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return Orders, nil
}

func (r *OrderRepository) Update(ctx context.Context, p *domain.Order) error {
	OrderID := utils.UUIDtoString(p.ID)

	n, err := r.q.UpdateOrder(ctx, queries.UpdateOrderParams{
		ID: OrderID, Quantity: int32(p.Quantity), Total: p.Total,
		UpdatedAt: p.UpdatedAt,
	})
	if err != nil {
		return mapError(err)
	}
	if n == 0 {
		return domainErr.ErrNotFound
	}

	return nil
}

func (r *OrderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	OrderID := utils.UUIDtoString(id)

	n, err := r.q.DeleteOrder(ctx, OrderID)
	if err != nil {
		return mapError(err)
	}
	if n == 0 {
		return domainErr.ErrNotFound
	}
	return nil
}