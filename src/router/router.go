package router

import (
	"go-api/src/middleware"
	"go-api/src/modules/customer"
	"go-api/src/modules/user"
	"net/http"

	"github.com/gorilla/mux"
)

type App struct {
	Router http.Handler
}

type HandlerMoudles struct {
	User     *user.Handler
	Customer *customer.Handler
}

func InitializedRouter() *mux.Router {
	return mux.NewRouter()
}
func RegisterRoutes(r *mux.Router, handler *HandlerMoudles) *App {

	handler.User.RegisterRoute(r)
	handler.Customer.RegisterRoute(r)
	loggedRouter := middleware.HandlerMiddleware(r)
	return &App{Router: loggedRouter}
}
