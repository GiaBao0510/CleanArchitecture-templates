package order

import (
	"time"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/google/uuid"
)

type CreateOrderRequest struct {
	Quantity int
	Total    float64
}

type UpdateOrderRequest struct {
	ID       uuid.UUID
	Quantity int
	Total    float64
}

type ListOrderRequest struct {
	Limit  int32
	Offset int32
}
type ListOrderResponse struct {
	Limit  int32
	Offset int32
	Items  []OrderResponse
}

type OrderResponse struct {
	ID        uuid.UUID `json:"id"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toOutput(o *domain.Order) OrderResponse {
	return OrderResponse{
		ID:        o.ID,
		Quantity:  o.Quantity,
		Total:     o.Total,
		CreatedAt: o.CreatedAt,
		UpdatedAt: o.UpdatedAt,
	}
}
