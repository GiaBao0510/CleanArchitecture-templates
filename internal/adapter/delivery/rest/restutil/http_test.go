package restutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apperror "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestQueryInt(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		fallback int
		want     int
		wantErr  bool
	}{
		{name: "fallback", fallback: 10, want: 10},
		{name: "valid", query: "?limit=25", fallback: 10, want: 25},
		{name: "negative", query: "?limit=-1", wantErr: true},
		{name: "not an integer", query: "?limit=one", wantErr: true},
		{name: "above int32", query: "?limit=2147483648", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/items"+tt.query, nil)
			got, err := QueryInt(r, "limit", tt.fallback)
			if (err != nil) != tt.wantErr {
				t.Fatalf("QueryInt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("QueryInt() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseUUIDFromRequest(t *testing.T) {
	want := uuid.New()
	r := httptest.NewRequest(http.MethodGet, "/items/"+want.String(), nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", want.String())
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, routeContext))

	got, err := ParseUUIDFromRequest(r)
	if err != nil {
		t.Fatalf("ParseUUIDFromRequest() error = %v", err)
	}
	if got != want {
		t.Fatalf("ParseUUIDFromRequest() = %s, want %s", got, want)
	}
}

func TestParseUUIDFromRequestRejectsInvalidUUID(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/items/not-a-uuid", nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", "not-a-uuid")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, routeContext))

	_, err := ParseUUIDFromRequest(r)
	if apperror.KindOf(err) != apperror.BadRequest {
		t.Fatalf("ParseUUIDFromRequest() error kind = %q, want %q", apperror.KindOf(err), apperror.BadRequest)
	}
}

func TestRespondWritesJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	Respond(recorder, http.StatusCreated, map[string]string{"status": "created"})

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	if got := strings.TrimSpace(recorder.Body.String()); got != `{"status":"created"}` {
		t.Fatalf("body = %q, want JSON object", got)
	}
}
