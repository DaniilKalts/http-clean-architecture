package products

import (
	"net/http"

	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/middlewares"
)

const basePath = "/api/v1/products"

func RegisterRoutes(mux *http.ServeMux, handler Handler) {
	mux.Handle("GET "+basePath, middlewares.Logging(http.HandlerFunc(handler.Get)))
	mux.Handle("POST "+basePath, middlewares.Logging(http.HandlerFunc(handler.Post)))
	mux.Handle("PATCH "+basePath, middlewares.Logging(http.HandlerFunc(handler.Patch)))
	mux.Handle("DELETE "+basePath, middlewares.Logging(http.HandlerFunc(handler.Delete)))
}
