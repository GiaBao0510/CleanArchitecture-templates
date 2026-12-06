package user

import (
	"net/http"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/dto/request"
	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/restutil"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

// Struct này đại diện cho một handler trong REST API để xử lý các yêu cầu liên quan đến người dùng. Nó chứa một trường `service` là một con trỏ đến `usecase.Service`, cho phép handler này gọi các phương thức của service để thực hiện các thao tác liên quan đến người dùng, chẳng hạn như tạo, cập nhật hoặc xóa người dùng.
type Handler struct {
	service *usecase.Service
}

// Khởi tạo
func NewHandler(service *usecase.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	req, err := request.DecodeJSON[CreateRequest](w, r)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userReq := domain.User{
		Name: req.Input().Name,
		Email: req.Input().Email,
	}
	if err != nil {
		resterror.Write(w, err)
		return
	}

	out, err := h.service.Create(r.Context(), userReq)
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
		http.Error(w, "Invalid limit parameter", http.StatusBadRequest)
		return
	}

	offset, err := restutil.QueryInt(r, "offset", 0)
	if err != nil || offset < 0 {
		http.Error(w, "Invalid offset parameter", http.StatusBadRequest)
		return
	}

	users, err := h.service.List(r.Context(), usecase.ListUserRequest{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	result := make([]UserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, UserResponse{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
		})
	}
	restutil.Respond(w, http.StatusOK, result)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		writeError(w, err)
		return
	}

	req, err := request.DecodeJSON[UpdateRequest](w, r)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	out, err := h.service.Update(r.Context(), req.Input(id))
	if err != nil {
		writeError(w, err)
		return
	}
	restutil.Respond(w, http.StatusOK, toResponse(out))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := restutil.ParseUUIDFromRequest(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
