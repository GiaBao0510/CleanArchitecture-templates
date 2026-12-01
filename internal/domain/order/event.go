package order

import (

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/google/uuid"
)

type Event = shared.Event[OrderSnapshot]
type EventType string

const (
	EventTypeOrderCreated EventType = "order.created"
	EventTypeOrderUpdated EventType = "order.updated"
	EventTypeOrderDeleted EventType = "order.deleted"
)

type OrderSnapshot struct {
	ID uuid.UUID
	Quantity int
	Total float64
}

func NewEvent(t EventType, e *Order) Event {
	return shared.NewEvent(string(t), e.ID, OrderSnapshot{
		ID: e.ID,
		Quantity: e.Quantity,
		Total: e.Total,
	})
}