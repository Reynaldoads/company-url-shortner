package http

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	httpSwagger "github.com/swaggo/http-swagger"
	"net/http"
	"time"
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

		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/api/swagger/doc.json"),
		))

		r.Route("/entry", func(r chi.Router) {

			r.With(httprate.Limit(
				60, time.Minute,
				httprate.WithLimitHandler(handlers.LimitRequestsByIP),
			)).Post("/", handlers.CreateEntry)

			r.With(httprate.Limit(
				60, time.Minute,
				httprate.WithLimitHandler(handlers.LimitRequestsByIP),
			)).Get("/{key}/redirect", handlers.RedirectURL)

			r.Get("/most-accessed", handlers.MostAccessedURLs)
			r.Get("/count", handlers.CountEntries)
			r.Get("/{key}", handlers.FindOneByShortKey)
			r.Delete("/{key}", handlers.DeleteEntry)
		})
	})

	return router
}
