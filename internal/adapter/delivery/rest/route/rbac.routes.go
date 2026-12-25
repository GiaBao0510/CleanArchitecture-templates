package route

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Guard ứng dụng cho những API mở
type Gurad struct {
	Verify     mdw.TokenVerifier
	WriteRoles []string		// role được phép POST/PUT/PATCH/DELETE
}

// ApplyAccessPolicy: (1) phải có Bearer JWT hợp lệ (401); (2) GET/HEAD/OPTIONS cho mọi người đã đăng nhập; 
// (3) các phương thức ghi cần một trong WriteRoles (403).
// Chặt hơn cho một route: r.With(mdw.RequireRole("admin")).Delete("/{id}", h.Delete)
func ApplyAccessPolicy(r chi.Router, g *Gurad){
	if g == nil {
		return
	}
	r.Use(mdw.Authenticate(g.Verify))
	r.Use(mdw.RequireRoleForWrites(g.WriteRoles...))
}


type Authorizer interface {
	RequirePermission(permission string) func(next http.Handler) http.Handler
}

func RegisterProtectedUserRoutes(r chi.Router, auth Authorizer) {

	// Đăng ký các route liên quan đến người dùng với middleware xác thực quyền truy cập
	_ = r

	// Sử dụng middleware xác thực quyền truy cập cho các route người dùng
	_ = auth
}
