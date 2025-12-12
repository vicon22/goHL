package utils

import (
	"net/http"

	"golang.org/x/time/rate"
)

var Limiter = rate.NewLimiter(rate.Limit(1000), 5000)

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем rate limiting для /api/users
		if r.URL.Path == "/api/users" {
			next.ServeHTTP(w, r)
			return
		}
		
		if !Limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

