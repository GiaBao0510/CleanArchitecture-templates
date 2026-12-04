package order

import (
	"errors"
	"net/http"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/dto/request"
	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/restutil"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
)

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := request.DecodeJSON[CreateRequest](w, r)
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	input := req.Input()
	out, err := h.service.Create(r.Context(), &domain.Order{
		Quantity: input.Quantity,
		Total:    input.Total,
	})
	if err != nil {
		resterror.Write(w, err)
		return
	}
	restutil.Respond(w, http.StatusCreated, toResponse(out))
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		resterror.Write(w, err)
		return
	}

	out, err := h.service.Get(r.Context(), id)
	if err != nil {
		resterror.Write(w, err)
		return
	}
	restutil.Respond(w, http.StatusOK, toResponse(out))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := restutil.QueryInt(r, "limit", 20)
	if err != nil || limit <= 0 || limit > 100 {
		writeBadRequest(w, errors.New("invalid limit parameter"))
		return
	}

	offset, err := restutil.QueryInt(r, "offset", 0)
	if err != nil {
		writeBadRequest(w, errors.New("invalid offset parameter"))
		return
	}

	orders, err := h.service.List(r.Context(), usecase.ListOrderRequest{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		resterror.Write(w, err)
		return
	}

	result := make([]OrderResponse, 0, len(orders))
	for _, o := range orders {
		result = append(result, OrderResponse{
			ID:        o.ID,
			Quantity:  o.Quantity,
			Total:     o.Total,
			CreatedAt: o.CreatedAt,
			UpdatedAt: o.UpdatedAt,
		})
	}
	restutil.Respond(w, http.StatusOK, result)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		resterror.Write(w, err)
		return
	}

	req, err := request.DecodeJSON[UpdateRequest](w, r)
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	out, err := h.service.Update(r.Context(), req.Input(id))
	if err != nil {
		resterror.Write(w, err)
		return
	}
	restutil.Respond(w, http.StatusOK, toResponse(out))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		resterror.Write(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		resterror.Write(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
