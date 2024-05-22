package api

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5/pgtype"
)

type TemplateResponse struct {
	ID          int64            `json:"id"`
	Vmid        int64            `json:"-"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Software    string           `json:"software"`
	Icon        string           `json:"icon"`
	Color       string           `json:"color"`
	Iface       pgtype.Text      `json:"-"`
	CreatedAt   pgtype.Timestamp `json:"created_at"`
	CreatedBy   int64            `json:"created_by"`
}

func (api *API) GetTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := api.DB.ListTemplates(r.Context())

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get templates from the database.")
		return
	}

	// Remove internal fields
	d := make([]TemplateResponse, len(templates))
	for i, template := range templates {
		d[i] = TemplateResponse(template)
	}

	render.JSON(w, r, d)
}

func (api *API) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id. It must be an integer.")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	render.JSON(w, r, TemplateResponse(template))
}

func (api *API) DeployTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id. It must be an integer.")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	vm, err := api.ProxClient.Node.VirtualMachine(r.Context(), int(template.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template VM. It may be missing from the instance.")
		return
	}

	newvmid, task, err := api.ProxClient.Clone(vm)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to clone template VM.")
		return
	}

	// Wait a second for clone to complete, saves a client request if clone is fast
	time.Sleep(time.Second)
	err = task.Ping(r.Context())
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get clone task status.")
		return
	}

	slog.Info("Cloned VM " + strconv.Itoa(newvmid) + " from template " + strconv.Itoa(int(template.Vmid)))

	deployment, err := api.DB.CreateDeployment(r.Context(), db.CreateDeploymentParams{
		UserID:     1,
		TemplateID: template.ID,
		Vmid:       int64(newvmid),
		TaskID:     string(task.UPID),
		Successful: task.IsSuccessful,
		Completed:  task.IsCompleted,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to commit deployment to database.")
		return
	}

	// Start the VM
	if deployment.Successful && deployment.Completed {
		newvm, err := api.ProxClient.Node.VirtualMachine(r.Context(), newvmid)
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get the cloned VM.")
			return
		}

		_, err = newvm.Start(r.Context())
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to start the cloned VM.")
			return
		}
	}

	render.JSON(w, r, DeploymentResponse(deployment))
}
