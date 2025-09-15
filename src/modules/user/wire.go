package user

import "github.com/google/wire"

var InitializedModule = wire.NewSet(
	InitializedRepository,
	InitializedService,
	InitializedHandler,
)
