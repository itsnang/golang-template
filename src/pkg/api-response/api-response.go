package response

import (
	"encoding/json"
	"go-api/src/pkg/logger"
	"net/http"
)

type ApiResponse struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	Metadata   interface{} `json:"meta,omitempty"`
	StatusCode int         `json:"-"`
}

type Option func(*ApiResponse)

func WithMeta(meta interface{}) Option {
	return func(r *ApiResponse) {
		r.Metadata = meta
	}
}

func WithStatusCode(code int) Option {
	return func(r *ApiResponse) {
		r.StatusCode = code
	}
}

// Success sends a 200 OK response with data
func Success(w http.ResponseWriter, data interface{}, opts ...Option) {
	respondJSON(w, "OK", "success", data, opts...)
}

// Success sends a 200 OK response with data
func SuccessWithMessage(w http.ResponseWriter, message string, data interface{}, opts ...Option) {
	respondJSON(w, "OK", message, data, opts...)
}

// Error sends an error response with custom status code
func Error(w http.ResponseWriter, code int, message string, opts ...Option) {
	opts = append(opts, WithStatusCode(code))
	respondJSON(w, "ERROR", message, nil, opts...)
}

func respondJSON(w http.ResponseWriter, status, message string, data interface{}, opts ...Option) {
	res := &ApiResponse{
		Status:     status,
		Message:    message,
		Data:       data,
		StatusCode: http.StatusOK,
	}

	for _, opt := range opts {
		opt(res)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.StatusCode)

	if err := json.NewEncoder(w).Encode(res); err != nil {
		logger.Error("failed to write response: ", err)
	}
}
