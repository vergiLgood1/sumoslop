package middleware

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sumoslop/api/internal/httpx"
)

// Counter is the fixed-window primitive the limiter needs.
type Counter interface {
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
}

// Limiter enforces a fixed-window request budget per key.
type Limiter struct {
	counter Counter
}

// NewLimiter builds a limiter over the given counter.
func NewLimiter(counter Counter) *Limiter { return &Limiter{counter: counter} }

// Allow reports whether the key may proceed and, when blocked, the seconds until reset.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int) {
	n, err := l.counter.Incr(ctx, key, window)
	if err != nil || n <= int64(limit) {
		return true, 0
	}
	return false, int(window.Seconds())
}

// RateLimit rejects requests over budget with 429 and a Retry-After header.
func RateLimit(l *Limiter, keyFn func(*http.Request) string, limit int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, retry := l.Allow(r.Context(), keyFn(r), limit, window)
			if !ok {
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				httpx.WriteError(w, httpx.TooMany())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP extracts the caller address. Forwarded headers are only honoured when the
// TCP peer is a loopback or private address, which is the case for a local reverse
// proxy and for a managed platform edge. A direct public client cannot spoof its way
// out of a rate limit by sending X-Forwarded-For.
func ClientIP(r *http.Request) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		peer = host
	}
	ip := net.ParseIP(peer)
	if ip == nil || (!ip.IsLoopback() && !ip.IsPrivate()) {
		return peer
	}
	if forwarded := lastForwardedIP(r.Header.Values("X-Forwarded-For")); forwarded != "" {
		return forwarded
	}
	return peer
}

// lastForwardedIP reads the rightmost entry, because each proxy appends the address it
// observed. Earlier entries can be client supplied.
func lastForwardedIP(values []string) string {
	last := ""
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			last = part
		}
	}
	if net.ParseIP(last) == nil {
		return ""
	}
	return last
}
