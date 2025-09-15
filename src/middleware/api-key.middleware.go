package middleware

import (
	response "go-api/src/pkg/api-response"
	"net/http"
)

type APIKeyConfig struct {
	APIKey  string
	IsCheck bool
}

func APIKeyMiddleware(cfg *APIKeyConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.IsCheck {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("X-API-Key")

			if key == "" || key != cfg.APIKey {
				response.Error(w, http.StatusUnauthorized, "Unauthorized: invalid or missing API key")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
