package order

import (
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	"github.com/google/uuid"
)

type CreateRequest struct {
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total"`
}

type UpdateRequest struct {
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total"`
}

func (r CreateRequest) Input() usecase.CreateOrderRequest {
	return usecase.CreateOrderRequest{
		Quantity: r.Quantity,
		Total:    r.Total,
	}
}

func (r UpdateRequest) Input(id uuid.UUID) usecase.UpdateOrderRequest {
	return usecase.UpdateOrderRequest{
		ID:       id,
		Quantity: r.Quantity,
		Total:    r.Total,
	}
}
