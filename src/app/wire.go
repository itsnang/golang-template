//go:build wireinject
// +build wireinject

package app

import (
	"go-api/src/core/db"
	"go-api/src/modules/customer"
	"go-api/src/modules/user"
	"go-api/src/router"

	"github.com/google/wire"
	"gorm.io/gorm"
)

func InitializedDB() (*db.App, error) {
	wire.Build(
		// db intialized
		db.InitializedConnection,
		db.RegisterConnection,
	)
	return &db.App{}, nil
}

func InitializedApp(db *gorm.DB) (*router.App, error) {

	wire.Build(
		router.InitializedRouter,

		// modules
		user.InitializedModule,
		customer.InitializedModule,

		wire.Struct(new(router.HandlerMoudles), "*"),

		// register routes
		router.RegisterRoutes,
	)
	return &router.App{}, nil
}
