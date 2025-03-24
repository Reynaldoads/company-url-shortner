package http

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/server/handlers"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter(ctx string, allowedOrigins []string, handlers *handlers.Handler) http.Handler {
	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"OPTIONS", "POST", "GET"},
		AllowedHeaders: []string{"Content-Type", "Accepts", "Origin"},
		MaxAge:         300,
	}))

	router.Route(ctx, func(r chi.Router) {
		r.Route("/entry", func(r chi.Router) {
			r.Post("/", handlers.CreateEntry)
			r.Get("/count", handlers.CountEntries)
			r.Get("/{key}", handlers.FindOneByShortKey)
			r.Delete("/{key}", handlers.DeleteEntry)
			r.Get("/{key}/redirect", handlers.RedirectURL)
		})
	})

	return router
}
