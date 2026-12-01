package shared

import (
	"time"

	"github.com/google/uuid"
)

// Phần mẫu event sẽ được dùng chung
type Event[T any] struct {
	ID          uuid.UUID `json:"id"`
	Type        string    `json:"type"`
	AggregateID uuid.UUID `json:"aggregate_id"`
	OccuredAt   time.Time `json:"occurred_at"`
	Payload     T         `json:"payload"`
}

func NewEvent[T any](eventType string, aggregateID uuid.UUID, payload T) Event[T] {
	return Event[T]{
		ID:          uuid.New(),
		Type:        eventType,
		AggregateID: aggregateID,
		OccuredAt:   time.Now().UTC(),
		Payload:     payload,
	}
}
