package home

import (
	"net/http"

	"github.com/chlyNiklas/rsc-fribourg/internal/web/layout"
	"github.com/go-chi/chi/v5"
)

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		layout.RenderPage(r.Context(), w, r, Home())
	}))
}
