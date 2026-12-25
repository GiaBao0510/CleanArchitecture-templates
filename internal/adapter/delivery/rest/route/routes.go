package route

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	mdw "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/middleware"
	orderREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/order"
	productREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/product"
	userREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/user"
)

// Dependency chứa cá Handler được Router sử dụng
type Dependencies struct {
	User    *userREST.Handler
	Order   *orderREST.Handler
	Product *productREST.Handler

	UserWebSocket http.Handler
}

// Hàm khỏi tạo cho Dependencies để gom các handler
func NewDependencies(
	user *userREST.Handler,
	order *orderREST.Handler,
	product *productREST.Handler,
) Dependencies {
	return Dependencies{
		User:    user,
		Order:   order,
		Product: product,
	}
}

// NewRouter tạo 1 Http router duy nhất cho ứng dụng
func NewRouter(deps Dependencies, logger *mdw.LoggingMiddleware) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RealIP) // chỉ an toàn sau reverse proxy đáng tin
	r.Use(mdw.RequestID)     // sớm nhất để mọi log phía sau có request_id
	r.Use(opts.Recover)      // ngay sau RequestID để log panic có request_id
	use(r, opts.Tracing)
	use(r, opts.CORS) // trước RateLimit để preflight OPTIONS không tính hạn mức
	use(r, opts.RateLimit)
	if opts.Metrics != nil {
		r.Use(opts.Metrics.Handler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		ApplyAccessPolicy(r, opts.Guard) // chi bảo vệ /api/v1
		// Đăng ký REST API của từng domain
		userREST.RegisterRoutes(r, deps.User)
		orderREST.RegisterRoutes(r, deps.Order)
		productREST.RegisterRoutes(r, deps.Product)
	})

	// đăng ký websocket endpoint
	if deps.UserWebSocket != nil {
		r.Handle("/ws/users", deps.UserWebSocket)
	}

	return r
}
