package order

import (
	"time"

	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	"github.com/google/uuid"
)

type OrderResponse struct {
	ID        uuid.UUID `json:"id"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(o usecase.OrderResponse) OrderResponse {
	return OrderResponse{
		ID:        o.ID,
		Quantity:  o.Quantity,
		Total:     o.Total,
		CreatedAt: o.CreatedAt,
		UpdatedAt: o.UpdatedAt,
	}
}
