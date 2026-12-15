package product

import (
	"time"

	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/google/uuid"
)

type CreateProductRequest struct {
	Name  string
	Price float64
}

type UpdateProductRequest struct {
	ID    uuid.UUID
	Name  string
	Price float64
}

type ListProductRequest struct {
	Limit  int32
	Offset int32
}

type ListProductResponse struct {
	Limit  int32
	Offset int32
	Items  []ProductResponse
}

type ProductResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toOutput(p *domain.Product) ProductResponse {
	return ProductResponse{
		ID:        p.ID,
		Name:      p.Name,
		Price:     p.Price,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
