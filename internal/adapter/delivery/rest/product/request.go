package product

import (
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	"github.com/google/uuid"
)

type CreateRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type UpdateRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func (r CreateRequest) Input() usecase.CreateProductRequest {
	return usecase.CreateProductRequest{
		Name:  r.Name,
		Price: r.Price,
	}
}

func (r UpdateRequest) Input(id uuid.UUID) usecase.UpdateProductRequest {
	return usecase.UpdateProductRequest{
		ID:    id,
		Name:  r.Name,
		Price: r.Price,
	}
}
