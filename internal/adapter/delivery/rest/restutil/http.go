package restutil

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const maxInt32 = 1<<31 - 1

func Respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func ParseUUIDFromRequest(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperror.New(apperror.BadRequest, "invalid id", err)
	}
	return id, nil
}

func QueryInt(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil || n < 0 || n > maxInt32 {
		return 0, errors.New("invalid query parameter: " + key)
	}
	return n, nil
}
