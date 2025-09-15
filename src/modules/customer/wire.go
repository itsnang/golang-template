package customer

import "github.com/google/wire"

var InitializedModule = wire.NewSet(
	NewInMemoryRepository,
	InitializedService,
	InitializedHandler,
)
