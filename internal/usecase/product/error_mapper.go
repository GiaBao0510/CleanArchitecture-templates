package product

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
	case errors.Is(err, domainErr.ErrNameIsRequired),
		errors.Is(err, domainErr.ErrEmailIsRequired),
		errors.Is(err, domainErr.ErrNotNegative):
		return apperror.From(err)
	case errors.Is(err, domainErr.ErrNotFound):
		return apperror.From(err)
	default:
		return apperror.From(err)
	}
}
