package repoerr

import (
	"context"
	"errors"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
)

var (
	ErrInvalidReference = shared.NewError(shared.ErrInvalid, "invalid reference")
	ErrInvalidData      = shared.NewError(shared.ErrInvalid, "invalid data")
	ErrInUse            = shared.NewError(shared.ErrConflict, "resource is in use")
	// Cố ý KHÔNG gắn kind để rơi vào Internal (HTTP 500).
	ErrUnavailable = errors.New("storage unavailable")
	ErrTimeout     = fmt.Errorf("query timeout: %w", context.DeadlineExceeded)
)
