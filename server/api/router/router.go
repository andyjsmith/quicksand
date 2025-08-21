package router

import (
	"log/slog"
	"net/http"

	"github.com/andyjsmith/quicksand/api"
	"github.com/andyjsmith/quicksand/internal/app"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func New(server *app.Server) *chi.Mux {
	r := chi.NewRouter()

	// Default middleware
	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	if server.Environment == app.Development {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{"https://*", "http://*"},
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"*"},
			AllowCredentials: true,
		}))
	}

	r.Route("/api/v1", func(r chi.Router) {
		a := api.API{Server: server}

		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("ok"))
			if err != nil {
				slog.Error("Failed to write response, " + err.Error())
			}
		})

		r.Route("/guac", func(r chi.Router) {
			gs := a.NewGuacServer()

			r.Handle("/tunnel", gs.WSServer)

			r.HandleFunc("/sessions", gs.HandleSessions)
		})

		r.Route("/templates", func(r chi.Router) {
			r.Get("/", a.ListTemplates)
			r.Get("/{id}", a.GetTemplate)
			r.Post("/{id}/deploy", a.DeployTemplate)
		})

		r.Route("/deployments", func(r chi.Router) {
			r.Get("/", a.ListDeployments)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", a.GetDeployment)
				r.Delete("/", a.DeleteDeployment)
				r.Post("/stop", a.StopDeployment)
				r.Post("/start", a.StartDeployment)
				r.Post("/restart", a.RestartDeployment)
				r.Post("/suspend", a.SuspendDeployment)

				r.Route("/agent", func(r chi.Router) {
					r.Route("/files", func(r chi.Router) {
						r.Get("/list", a.ListFiles)
						r.Get("/download", a.GetFile)
						r.Post("/upload", a.UploadFile)
					})
					r.Route("/exec", func(r chi.Router) {
						r.Get("/shell", a.OpenShell)
					})
				})
			})
		})

		r.Route("/networks", func(r chi.Router) {
			r.Get("/", a.ListNetworks)
		})

		r.Route("/tasks", func(r chi.Router) {
			r.Get("/", a.GetUserTasks)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Route("/templates", func(r chi.Router) {
				r.Get("/", a.ListTemplatesAdmin)
				r.Put("/", a.NewTemplate)
				r.Get("/{id}", a.GetTemplateAdmin)
				r.Put("/{id}", a.UpdateTemplate)
				r.Delete("/{id}", a.DeleteTemplate)
			})

			r.Route("/networks", func(r chi.Router) {
				r.Get("/", a.ListNetworksAdmin)
				r.Post("/", a.UpdateNetworksAdmin)
				r.Get("/interfaces", a.GetAvailableInterfaces)
			})

			r.Route("/events", func(r chi.Router) {
				r.Get("/", a.GetEvents)
			})

			r.Route("/config", func(r chi.Router) {
				r.Get("/", a.GetConfig)
				r.Post("/backup", a.BackupConfiguration)
				r.Post("/restore", a.RestoreConfiguration)
			})
		})
	})

	return r
}
