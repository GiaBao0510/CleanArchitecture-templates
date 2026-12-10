package order

import (
	"time"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/google/uuid"
)

type Order struct {
	ID uuid.UUID
	Quantity int
	Total float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrder(quantity int, total float64) (*Order, error){
	
	if err := validation(quantity, total); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Order{
		ID: uuid.New(),
		Quantity: quantity,
		Total: total,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func validation(quantity int, total float64) error{
	if quantity < 0 {
		return domainErr.ErrNotNegative
	}

	if total < 0 {
		return domainErr.ErrNotNegative
	}

	return nil
}

func (o *Order) Update(quantity int, total float64) error {
	if err := validation(quantity, total); err != nil {
		return err
	}

	o.Quantity, o.Total, o.UpdatedAt = quantity, total, time.Now()
	return nil
}