package pages

import (
	"context"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/chlyNiklas/rsc-fribourg/internal/content"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/layout"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/weberror"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	content GetPager
}

type GetPager interface {
	GetPage(ctx context.Context, page string) (content *content.Content, err error)
}

func New(content GetPager) *Handler {
	return &Handler{content: content}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Handle("/pages/{page_id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pageID := r.PathValue("page_id")

		page, err := h.content.GetPage(r.Context(), pageID)
		if err != nil {
			weberror.WriteResponse(r.Context(), w, r, err)
			return
		}

		layout.RenderPage(r.Context(), w, r, rawHTML(page.HTMLMarkup))
	}))
}

func rawHTML(r io.Reader) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.Copy(w, r)
		return err
	})
}
