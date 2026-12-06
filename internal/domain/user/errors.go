package user

import (
	"fmt"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
)

// domain user error
var (
	ErrNameRequired  = fmt.Errorf("%w: name is required", shared.ErrInvalid)
	ErrNameTooLong   = fmt.Errorf("%w: name is too long", shared.ErrInvalid)
	ErrEmailRequired = fmt.Errorf("%w: email is required", shared.ErrInvalid)
	ErrEmailInvalid  = fmt.Errorf("%w: email is invalid", shared.ErrInvalid)
)