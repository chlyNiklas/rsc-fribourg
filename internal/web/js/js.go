// Package js packages all the minified js files.
package js

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
)

//go:generate pnpm run build:js

//go:embed dist
var embedded embed.FS

// Assets returns the generated JS files.
func Assets() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

type Handler struct {
	assets fs.FS
}

func New(assets fs.FS) *Handler {
	return &Handler{assets: assets}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Handle("/js/*", http.StripPrefix("/js/", http.FileServer(http.FS(h.assets))))
}
