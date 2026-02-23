package v1

import (
	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/resources/products"
	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/resources/users"
)

type Handlers struct {
	Users    users.Handler
	Products products.Handler
}

func NewHandlers() Handlers {
	return Handlers{
		Users:    users.NewHandler(),
		Products: products.NewHandler(),
	}
}
