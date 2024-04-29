package router

import (
	"log/slog"
	"net/http"

	"github.com/andyjsmith/quicksand/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func New(appConf *config.AppConfig) *chi.Mux {
	r := chi.NewRouter()

	// Default middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// CORS for development
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:53717", "http://localhost:8081"},
		AllowCredentials: true,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("ok"))
			if err != nil {
				slog.Error("Failed to write response", err)
			}
		})

		r.Route("/guac", func(r chi.Router) {
			gs := NewGuacServer(appConf.GuacdAddr)

			r.Handle("/tunnel", gs.Server)
			r.Handle("/tunnel-ws", gs.WSServer)

			r.HandleFunc("/sessions", gs.HandleSessions)
		})
	})

	return r
}
