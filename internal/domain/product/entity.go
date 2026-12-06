package product

import (
	"time"

	"github.com/google/uuid"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
)

type Product struct {
	ID uuid.UUID
	Name string
	Price float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewProduct(p Product) (*Product, error){
	
	if err := validation(p); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Product{
		ID: uuid.New(),
		Name: p.Name,
		Price: p.Price,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func validation(p Product) error{
	if p.Name == "" {
		return domainErr.ErrNameIsRequired
	}

	if p.Price < 0 {
		return domainErr.ErrNotNegative
	}

	return nil
}