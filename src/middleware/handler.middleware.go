package middleware

import (
	"go-api/src/pkg/logger"
	"net/http"
	"time"
)

func HandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Capture response status
		ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(ww, r)

		duration := time.Since(start)

		logger.Infof("%s %s %s - %d %s from %s\n",
			r.Method,
			r.URL.Path,
			r.URL.RawQuery,
			ww.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// responseWriter captures the status code for logging
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
