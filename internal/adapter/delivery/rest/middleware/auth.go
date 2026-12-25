package middleware

import (
	"context"
	"net/http"
	"strings"
)

type Principal struct {
	Subject string
	Roles   []string
}

type TokenVerifier func(token string) (Principal, error)

func Authenticate(verify TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				unauthorized(w, "missing bearer token")
				return
			}
			p, err := verify(strings.TrimSpace(token))
			if err != nil {
				unauthorized(w, "invalid or expired token") // không lộ lý do cụ thể
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey, p)))
		})
	}
}

// Chưa đăng nhập -> 401, thiếu quyền -> 403
func RequireRole(roles ...string) func(http.Handler) http.Handler {}

// RequireRoleForWritess: GET/HEAD/OPTIONS qua; GET/POST/PUT/PATCH/DELETE cần role.
func RequireRoleForWritess(roles ...string) func(http.Handler) http.Handler {}
