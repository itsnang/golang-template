package user

import (
	response "go-api/src/pkg/api-response"
	"go-api/src/pkg/logger"
	"net/http"
)

type Handler struct {
	service UserService
}

func InitializedHandler(s UserService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {

	users, err := h.service.GetUsers()
	logger.Infow("func GetUsers", "return all users", users)

	if err != nil {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}

	response.Success(w, users)
}
