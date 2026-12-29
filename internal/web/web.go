package web

import (
	"github.com/chlyNiklas/rsc-fribourg/internal/web/css"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/home"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/js"
	"github.com/chlyNiklas/rsc-fribourg/internal/web/layout"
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
		chimiddleware.Logger,
		chimiddleware.Recoverer,
		layout.Middleware,
	)

	css.New(css.Assets()).RegisterRoutes(r)
	js.New(js.Assets()).RegisterRoutes(r)
	home.New().RegisterRoutes(r)

	return r
}
