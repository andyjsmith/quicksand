package api

import (
	"encoding/json"
	"errors"
	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/go-chi/render"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type Backup struct {
	Timestamp time.Time      `json:"timestamp"`
	Config    *config.Config `json:"config"`
	Templates []db.Template  `json:"templates"`
	Users     []db.User      `json:"users"`
}

func (api *API) BackupConfiguration(w http.ResponseWriter, r *http.Request) {
	templates, err := api.DB.ListTemplates(r.Context())
	if err != nil {
		ErrorResponse(w, r, err, http.StatusNotFound, "Failed to get templates")
		return
	}

	cfg := config.Get()

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	w.Header().Set("Content-Disposition", "attachment; filename=quicksand_backup_"+timestamp+".conf")

	render.JSON(w, r, Backup{
		Timestamp: time.Now(),
		Config:    &cfg,
		Templates: templates,
		Users:     nil,
	})
}

func (api *API) RestoreConfiguration(w http.ResponseWriter, r *http.Request) {
	var b Backup

	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse backup")
		return
	}

	if b.Config == nil && b.Users == nil && b.Templates == nil {
		ErrorResponse(w, r, errors.New("backup missing required fields"), http.StatusBadRequest, "Backup missing required fields")
		return
	}

	if b.Config != nil {
		config.Set(b.Config)
		slog.Info("Restored configuration")
	}

	if b.Users != nil {
		// TODO
		slog.Info("Restored users")
	}

	if b.Templates != nil {
		// Drop all deployments
		err := api.DB.DeleteAllDeployments(r.Context())
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete all deployments")
			return
		}
		slog.Debug("Deleted all deployments")

		// Drop all templates
		err = api.DB.DeleteAllTemplates(r.Context())
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete all templates")
			return
		}
		slog.Debug("Deleted all templates")

		// Drop all events
		err = api.DB.DeleteAllEvents(r.Context())
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete all events")
			return
		}
		slog.Debug("Deleted all events")

		for _, t := range b.Templates {
			_, err := api.DB.CreateTemplate(r.Context(), db.CreateTemplateParams{
				Enabled:     t.Enabled,
				Vmid:        t.Vmid,
				Name:        t.Name,
				Description: t.Description,
				Software:    t.Software,
				Icon:        t.Icon,
				Color:       t.Color,
				Iface:       t.Iface,
				Username:    t.Username,
				Password:    t.Password,
				CreatedAt:   t.CreatedAt,
				CreatedBy:   t.CreatedBy,
			})
			if err != nil {
				ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create template")
				return
			}
		}
		slog.Info("Restored templates")
	}
}
