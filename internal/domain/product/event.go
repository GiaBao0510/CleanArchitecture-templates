package product

import (
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/google/uuid"
)

type Event = shared.Event[ProductSnapshot]
type EventType string

const (
	EventTypeProductCreated EventType = "product.created"
	EventTypeProductUpdated EventType = "product.updated"
	EventTypeProductDeleted EventType = "product.deleted"
)

type ProductSnapshot struct {
	ID    uuid.UUID
	Name  string
	Price float64
}

func NewEvent(t EventType, e *Product) Event {
	return shared.NewEvent(string(t), e.ID, ProductSnapshot{
		ID:    e.ID,
		Name:  e.Name,
		Price: e.Price,
	})
}
