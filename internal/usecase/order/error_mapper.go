package order

import (
	"errors"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func mapError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, domainErr.ErrNotNegative):
		return apperror.New(apperror.Invalid, "invalid order data", err)
	case errors.Is(err, domainErr.ErrNotFound):
		return apperror.New(apperror.NotFound, "order not found", err)
	default:
		return apperror.New(apperror.Internal, "internal server error", err)
	}
}
