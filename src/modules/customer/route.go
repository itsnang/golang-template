package customer

import "github.com/gorilla/mux"

type App struct {
	Router *mux.Router
}

func (handler *Handler) RegisterRoute(r *mux.Router) *App {
	r.HandleFunc("/customer", handler.GetAll).Methods("GET")
	return &App{Router: r}
}
