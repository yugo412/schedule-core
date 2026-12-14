package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/yugo412/schedule-core/internal/api"
)

const (
	rateLimitWindow   = time.Minute
	visitorTTL        = 3 * time.Minute
	cleanupInterval   = time.Minute
	rateLimitRetryFor = "60"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func RateLimit(perMinute int) func(http.Handler) http.Handler {
	if perMinute <= 0 {
		return func(next http.Handler) http.Handler {
			return next
		}
	}

	limit := rate.Every(rateLimitWindow / time.Duration(perMinute))

	var (
		mutex       sync.Mutex
		visitors    = make(map[string]*visitor)
		lastCleanup = time.Now()
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			ip := clientIP(r)

			mutex.Lock()

			if now.Sub(lastCleanup) > cleanupInterval {
				for key, value := range visitors {
					if now.Sub(value.lastSeen) > visitorTTL {
						delete(visitors, key)
					}
				}

				lastCleanup = now
			}

			current, ok := visitors[ip]
			if !ok {
				current = &visitor{
					limiter: rate.NewLimiter(limit, perMinute),
				}
				visitors[ip] = current
			}

			current.lastSeen = now
			allowed := current.limiter.Allow()

			mutex.Unlock()

			if !allowed {
				w.Header().Set("Retry-After", rateLimitRetryFor)
				api.Error(
					w,
					http.StatusTooManyRequests,
					"rate_limit_exceeded",
					"Too many requests",
				)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")

		return strings.TrimSpace(parts[len(parts)-1])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
