package transport

import (
	"net/http"

	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1"
)

type Router struct {
	mux *http.ServeMux
}

func NewRouter(deps Dependencies) *Router {
	_ = deps

	mux := http.NewServeMux()
	v1.RegisterRoutes(mux)
	return &Router{mux: mux}
}

func (r *Router) Handler() http.Handler {
	return r.mux
}
