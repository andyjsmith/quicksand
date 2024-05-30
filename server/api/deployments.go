package api

import (
	"net/http"
	"strconv"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5/pgtype"
)

type DeploymentResponse struct {
	ID         int64               `json:"id"`
	UserID     int64               `json:"user_id"`
	TemplateID int64               `json:"template_id"`
	Vmid       int32               `json:"-"`
	Successful bool                `json:"successful"`
	Completed  bool                `json:"completed"`
	Status     db.DeploymentStatus `json:"status"`
	CreatedAt  pgtype.Timestamp    `json:"created_at"`
}

type UserDeploymentResponse struct {
	ID            int64               `json:"id"`
	UserID        int64               `json:"user_id"`
	TemplateID    int64               `json:"template_id"`
	Vmid          int32               `json:"-"`
	Successful    bool                `json:"successful"`
	Completed     bool                `json:"completed"`
	CreatedAt     pgtype.Timestamp    `json:"created_at"`
	Status        db.DeploymentStatus `json:"status"`
	TemplateName  pgtype.Text         `json:"template_name"`
	TemplateIcon  pgtype.Text         `json:"template_icon"`
	TemplateColor pgtype.Text         `json:"template_color"`
}

func (api *API) GetDeployment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse deployment id")
		return
	}

	deployment, err := api.DB.GetUserDeployment(r.Context(), db.GetUserDeploymentParams{ID: id, UserID: 1}) // TODO: get user id from auth
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get deployment")
		return
	}

	render.JSON(w, r, DeploymentResponse(deployment))
}

func (api *API) ListDeployments(w http.ResponseWriter, r *http.Request) {
	deployments, err := api.DB.ListUserDeployments(r.Context(), 1)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get deployments")
		return
	}

	// Remove internal fields
	d := make([]UserDeploymentResponse, len(deployments))
	for i, deployment := range deployments {
		d[i] = UserDeploymentResponse(deployment)
	}

	render.JSON(w, r, d)
}

func (api *API) DeleteDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse deployment id")
		return
	}

	// Get deployment from DB
	deployment, err := api.DB.GetDeployment(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get deployment")
		return
	}

	// Stop VM in Proxmox
	stopTask, err := api.ProxClient.StopVM(int(deployment.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete deployment")
		return
	}

	// Create task in DB
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(stopTask.UPID),
		Vmid:         int32(deployment.Vmid),
		Type:         db.TaskTypeDestroy,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create destroy task")
		return
	}

	// Delete deployment from DB
	err = api.DB.DeleteDeployment(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete deployment")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
