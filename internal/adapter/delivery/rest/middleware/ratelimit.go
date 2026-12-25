package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
)

type RateLimitOptions struct {
	RequestsPerSecond float64
	Burst             int
	IdleTTL           time.Duration // IP không hoạt động quá lâu thì bị dọn
}

type rateLimiter struct {
	opts      RateLimitOptions
	now       func() time.Time
	mu        sync.Mutex
	visitors  map[string]*visitor
	lastSweep time.Time
}

func RateLimit(o RateLimitOptions) func(http.Handler) http.Handler {
	return newRateLimiter(o, time.Now()).middleware
}

func (rl *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.allow(clientIP(r)) {
			retry := int(math.Ceil(1 / rl.opts.RequestsPerSecond))
			w.Header().Set("Retry-After", strconv.Itoa(max(retry, 1)))
			resterror.Write(w, apperror.New(apperror.RateLimited, "too many requests", nil))
		}
		next.ServeHTTP(w, r)
	})
}

// allow dùng token bucket của golang.org/x/time/rate, mỗi IP một bucket.
// sweepLocked dọn IP cũ ngay trên đường request (≤ mỗi IdleTTL một lần) nên không cần goroutine nền.