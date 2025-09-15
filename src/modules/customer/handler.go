package customer

import (
	response "go-api/src/pkg/api-response"
	"net/http"
)

type Handler struct {
	service Service
}

func InitializedHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetAll()

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	response.Success(w, data)
}
