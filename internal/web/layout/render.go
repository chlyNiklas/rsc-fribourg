// Package layout contains the websites layout as well as the logic to render the layout or not depending on weather it is fetched by browser or htmx.
package layout

import (
	"context"
	"io"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
)

// RenderPage renders a page. If the HX-Request header is set, the component
// gets rendered without the full document layout.
func RenderPage(ctx context.Context, w io.Writer, r *http.Request, component templ.Component) {
	title := GetTitle(ctx, "RSC Fribourg")

	slog.Debug("HX-Request", "value", r.Header.Get("HX-Request"))
	ctx = templ.WithChildren(ctx, component)
	if r.Header.Get("HX-Request") != "true" {
		component = Base(title)
	} else {
		component = Page(title)
	}

	if err := component.Render(ctx, w); err != nil {
		slog.Error("error while rendering component", "err", err, "ctx", ctx)
	}
}

// RenderComponent renders a component alone.
func RenderComponent(ctx context.Context, w io.Writer, r *http.Request, component templ.Component) {
	ctx = templ.WithChildren(ctx, component)
	if err := Component().Render(ctx, w); err != nil {
		slog.Error("error while rendering component", "err", err, "ctx", ctx)
	}
}
