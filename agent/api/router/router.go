package router

import (
	"log/slog"
	"net/http"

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
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("ok"))
			if err != nil {
				slog.Error("Failed to write response, " + err.Error())
			}
		})

		r.Get("/version", api.GetVersion)

		r.Route("/files", func(r chi.Router) {
			r.Get("/", api.ListFiles)
			r.Post("/", api.UploadFile)
			r.Get("/{name}", api.GetFile)
		})

		r.Route("/system", func(r chi.Router) {
			r.Get("/info", api.GetSystemInfo)
			r.Get("/stats", api.GetSystemStats)
			r.Get("/processes", api.GetSystemProcesses)
		})

		r.Route("/exec", func(r chi.Router) {
			r.Post("/cmd", api.ExecCommand) // should take a output parameter for whether to wait for cmd to finish and return output or to run async
			r.Post("/shell", api.ExecShell)
		})
	})

	return r
}
