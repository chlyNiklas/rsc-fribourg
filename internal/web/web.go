package web

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/chlyNiklas/rsc-fribourg/internal/content"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/css"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/home"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/js"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/layout"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/pages"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

//go:generate go tool templ generate
//go:generate pnpm run build:css
//go:generate pnpm run build:js
//

func NewRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(
		chimiddleware.RequestID,
		requestLogger,
		chimiddleware.Recoverer,
		layout.Middleware,
	)

	css.New(css.Assets()).RegisterRoutes(r)
	js.New(js.Assets()).RegisterRoutes(r)
	home.New().RegisterRoutes(r)

	contentService := &content.Service{}

	pages.New(contentService).RegisterRoutes(r)

	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.InfoContext(r.Context(), "request",
			"request_id", chimiddleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"bytes", ww.BytesWritten(),
			"duration", time.Since(start),
		)
	})
}
