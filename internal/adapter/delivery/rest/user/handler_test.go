package user

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	shared "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	usecase "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type fakeService struct {
	out usecase.UserResponse
	err error
}

func (f fakeService) Create(ctx context.Context, in usecase.CreateUserRequest) (usecase.UserResponse, error) {
	return f.out, f.err
}
func (f fakeService) Get(ctx context.Context, id uuid.UUID) (usecase.UserResponse, error) {
	return f.out, f.err
}
func (f fakeService) List(ctx context.Context, req usecase.ListUserRequest) (usecase.ListUserResponse, error) {
	return usecase.ListUserResponse{Items: []usecase.UserResponse{f.out}}, f.err
}
func (f fakeService) Update(ctx context.Context, req usecase.UpdateUserRequest) (usecase.UserResponse, error) {
	return f.out, f.err
}
func (f fakeService) Delete(ctx context.Context, id uuid.UUID) error { return f.err }

func serve(svc usecase.IUserService, method, path, body string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(svc))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestHandlerErrorStatuses(t *testing.T) {
	id := uuid.NewString()
	tests := []struct {
		name, method, path, body string
		svc                      fakeService
		wantStatus               int
		wantCode                 string
	}{
		{"id sai định dạng", "PUT", "/users/abc", `{"name":"A","email":"a@x.com"}`, fakeService{}, 400, "BAD_REQUEST"},
		{"tên rỗng", "PUT", "/users/" + id, `{"name":"","email":"a@x.com"}`, fakeService{err: apperror.From(domainErr.ErrNameIsRequired)}, 422, "INVALID"},
		{"không tìm thấy", "GET", "/users/" + id, "", fakeService{err: apperror.From(shared.ErrNotFound)}, 404, "NOT_FOUND"},
		{"email trùng", "POST", "/users/", `{"name":"A","email":"a@x.com"}`, fakeService{err: apperror.From(domainErr.ErrEmailIsAlreadyUsed)}, 409, "CONFLICT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(tt.svc, tt.method, tt.path, tt.body)
			var got map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &got)
			if rec.Code != tt.wantStatus || got["code"] != tt.wantCode {
				t.Fatalf("status %d code %v, want %d %s (%s)", rec.Code, got["code"], tt.wantStatus, tt.wantCode, rec.Body)
			}
		})
	}
}
