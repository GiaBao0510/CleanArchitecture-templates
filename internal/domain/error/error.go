package error

import "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"

type kindError struct{
	msg string
	kind error
}

func(e *kindError) Error() string {return e.msg}
func(e *kindError) Unwrap() error {return e.kind}

func invalid(msg string) error {return &kindError{msg: msg, kind: shared.ErrInvalid}}
func exists(msg string) error {return &kindError{msg: msg, kind: shared.ErrAlreadyExists}}

var (
	// Loại INVALID (HTTP 422)
	ErrNotNegative     = invalid("The input must not be negative")
	ErrNameIsRequired  = invalid("Name is required")
	ErrEmailIsInvalid  = invalid("Invalid email address")
	ErrEmailIsRequired = invalid("Email is required")
	ErrInvalidName     = invalid("Invalid name")
	ErrInvalidEmail    = invalid("Invalid email format")
	ErrNameIsTooLong   = invalid("Name is too long")
	ErrInvalidID       = invalid("Invalid ID format")

	// Loại ALREADY EXISTS (HTTP 409)
	ErrEmailIsAlreadyUsed = exists("Email is already used")
	ErrDuplicate          = exists("Duplicate entry")

	// Loại NOT FOUND (HTTP 404): DÙNG CHUNG biến với shared,
	// nên adapter nào trả shared.ErrNotFound hay domainErr.ErrNotFound đều khớp.
	ErrNotFound = shared.ErrNotFound
)
