package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)


func NewRouter(allowedOrigins []string) http.Handler {
	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"OPTIONS", "POST", "GET"},
		AllowedHeaders: []string{"Content-Type", "Accepts", "Origin"},
		MaxAge:         300,
	}))
	
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Server is running"))
	})

	return router
}
