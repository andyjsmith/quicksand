package router

import (
	"github.com/andyjsmith/quicksand/agent/api"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New() *chi.Mux {
	r := chi.NewRouter()

	// Default middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/files", func(r chi.Router) {
			r.Get("/", api.ListFiles)
			r.Post("/", api.UploadFile)
			r.Get("/{name}", api.GetFile)
		})
	})

	return r
}
