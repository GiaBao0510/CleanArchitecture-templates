package user

import (
	"errors"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

// mapError chuyển lỗi đặc thù của User domain
// thành loại lỗi chung mà các delivery adapters hiểu.
func mapError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, domainErr.ErrInvalidID),
		errors.Is(err, domainErr.ErrInvalidName),
		errors.Is(err, domainErr.ErrInvalidEmail),
		errors.Is(err, domainErr.ErrNameIsRequired),
		errors.Is(err, domainErr.ErrNameIsTooLong),
		errors.Is(err, domainErr.ErrEmailIsRequired),
		errors.Is(err, domainErr.ErrEmailIsInvalid),
		errors.Is(err, shared.ErrInvalidData):
		return apperror.From(err)

	case errors.Is(err, domainErr.ErrNotFound):
		return apperror.From(err)

	case errors.Is(err, domainErr.ErrEmailIsAlreadyUsed),
		errors.Is(err, shared.ErrAlreadyExists),
		errors.Is(err, shared.ErrEmailAlreadyExists):
		return apperror.From(err)

	default:
		return apperror.From(err)
	}
}
