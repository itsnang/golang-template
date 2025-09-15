package user

import (
	"go-api/src/middleware"

	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
}

func (handler *Handler) RegisterRoute(r *mux.Router) *App {
	apiKey := "your-secret-api-key"
	r.Use(middleware.APIKeyMiddleware(&middleware.APIKeyConfig{APIKey: apiKey, IsCheck: true}))
	r.HandleFunc("/users", handler.GetUsers).Methods("GET")
	return &App{Router: r}
}
