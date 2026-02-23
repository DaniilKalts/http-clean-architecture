package v1

import (
	"net/http"

	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/resources/products"
	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/resources/users"
)

func RegisterRoutes(mux *http.ServeMux) {
	handlers := NewHandlers()

	users.RegisterRoutes(mux, handlers.Users)
	products.RegisterRoutes(mux, handlers.Products)
}
