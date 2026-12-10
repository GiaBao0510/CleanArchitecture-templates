package constant


type EventType string

const (
	EventTypeUserCreated EventType = "user.created"
	EventTypeUserUpdated EventType = "user.updated"
	EventTypeUserDeleted EventType = "user.deleted"
)

// Thông tin các quy ước
const (
	StatusClientClosedRequest = 499
)