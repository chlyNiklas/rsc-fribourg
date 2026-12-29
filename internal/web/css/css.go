// Package css packages minified tailwind css.
package css

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
)

//go:generate pnpm run build:css

//go:embed output.css
var embedded embed.FS

// Assets returns the generated CSS files.
func Assets() fs.FS {
	return embedded
}

type Handler struct {
	assets fs.FS
}

func New(assets fs.FS) *Handler {
	return &Handler{assets: assets}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Handle("/css/*", http.StripPrefix("/css/", http.FileServer(http.FS(h.assets))))
}
