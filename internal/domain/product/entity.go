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

func NewProduct(name string, price float64) (*Product, error){
	
	if err := validation(name, price); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Product{
		ID: uuid.New(),
		Name:name,
		Price: price,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func validation(name string, price float64) error{
	if name == "" {
		return domainErr.ErrNameIsRequired
	}

	if price < 0 {
		return domainErr.ErrNotNegative
	}

	return nil
}