package products

import (
	"net/http"

	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http/v1/resources/products/methods"
)

type Handler interface {
	Get(http.ResponseWriter, *http.Request)
	Post(http.ResponseWriter, *http.Request)
	Patch(http.ResponseWriter, *http.Request)
	Delete(http.ResponseWriter, *http.Request)
}

type handler struct{}

var _ Handler = (*handler)(nil)

func NewHandler() Handler {
	return &handler{}
}

func (h *handler) Get(w http.ResponseWriter, r *http.Request) {
	methods.Get(w, r)
}

func (h *handler) Post(w http.ResponseWriter, r *http.Request) {
	methods.Post(w, r)
}

func (h *handler) Patch(w http.ResponseWriter, r *http.Request) {
	methods.Patch(w, r)
}

func (h *handler) Delete(w http.ResponseWriter, r *http.Request) {
	methods.Delete(w, r)
}
