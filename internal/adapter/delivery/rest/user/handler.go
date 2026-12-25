package user

import (
	"net/http"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/dto/request"
	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/restutil"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

// Struct này đại diện cho một handler trong REST API để xử lý các yêu cầu liên quan đến người dùng. Nó chứa một trường `service` là một con trỏ đến `usecase.Service`, cho phép handler này gọi các phương thức của service để thực hiện các thao tác liên quan đến người dùng, chẳng hạn như tạo, cập nhật hoặc xóa người dùng.
type Handler struct {
	service usecase.IUserService
}

// Khởi tạo
func NewHandler(service usecase.IUserService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	req, err := request.DecodeJSON[CreateRequest](w, r)
	if err != nil {
		resterror.Write(w, resterror.BadRequest("Invalid request body", err))
		return
	}

	out, err := h.service.Create(r.Context(), req.Input())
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
		resterror.Write(w, resterror.BadRequest("Invalid limit parameter", err))
		return
	}

	offset, err := restutil.QueryInt(r, "offset", 0)
	if err != nil || offset < 0 {
		resterror.Write(w, resterror.BadRequest("Invalid offset parameter", err))
		return
	}

	out, err := h.service.List(r.Context(), usecase.ListUserRequest{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		resterror.Write(w, err)
		return
	}

	items := make([]UserResponse, 0, len(out.Items))
	for _, u := range out.Items {
		items = append(items, toResponse(u))
	}
	restutil.Respond(w, http.StatusOK, items)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		resterror.Write(w, err)
		return
	}

	req, err := request.DecodeJSON[UpdateRequest](w, r)
	if err != nil {
		resterror.Write(w, resterror.BadRequest("invalid request body", err))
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
