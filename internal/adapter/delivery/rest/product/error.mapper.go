package product

import (
	"errors"
	"net/http"

	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

func badRequestError(err error) error {
	return apperror.New(apperror.BadRequest, "invalid request", err)
}

func writeBadRequest(w http.ResponseWriter, err error) {
	if err == nil {
		err = errors.New("invalid request")
	}
	resterror.Write(w, badRequestError(err))
}
