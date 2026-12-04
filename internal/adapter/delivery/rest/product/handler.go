package product

import (
	"errors"
	"net/http"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/dto/request"
	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/restutil"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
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
	out, err := h.service.Create(r.Context(), &domain.Product{
		Name:  input.Name,
		Price: input.Price,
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

	products, err := h.service.List(r.Context(), usecase.ListProductRequest{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		resterror.Write(w, err)
		return
	}

	result := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		result = append(result, ProductResponse{
			ID:        p.ID,
			Name:      p.Name,
			Price:     p.Price,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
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
