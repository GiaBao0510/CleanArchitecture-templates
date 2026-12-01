package user

import (

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/google/uuid"
)

type Event = shared.Event[UserSnapshot]
 
type EventType string

const (
	EventTypeUserCreated EventType = "user.created"
	EventTypeUserUpdated EventType = "user.updated"
	EventTypeUserDeleted EventType = "user.deleted"
)

type UserSnapshot struct {
	ID    uuid.UUID
	Name  string
	Email string
}

func NewEvent(eventType EventType, u *User) Event {
	return shared.NewEvent(string(eventType), u.ID, UserSnapshot{
		ID: u.ID,
		Name: u.Name,
		Email: u.Email,
	})
}
