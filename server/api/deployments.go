package api

import (
	"fmt"
	"net/http"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/tasks"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type DeploymentResponse struct {
	ID         uuid.UUID           `json:"id"`
	UserID     uuid.UUID           `json:"user_id"`
	TemplateID uuid.UUID           `json:"template_id"`
	Vmid       int32               `json:"-"`
	Name       string              `json:"name"`
	Successful bool                `json:"successful"`
	Completed  bool                `json:"completed"`
	Status     db.DeploymentStatus `json:"status"`
	Network    string              `json:"network"`
	CreatedAt  pgtype.Timestamp    `json:"created_at"`
}

type UserDeploymentResponse struct {
	ID           uuid.UUID           `json:"id"`
	UserID       uuid.UUID           `json:"user_id"`
	TemplateID   uuid.UUID           `json:"template_id"`
	Vmid         int32               `json:"-"`
	Name         string              `json:"name"`
	Successful   bool                `json:"successful"`
	Completed    bool                `json:"completed"`
	CreatedAt    pgtype.Timestamp    `json:"created_at"`
	Status       db.DeploymentStatus `json:"status"`
	Network      string              `json:"network"`
	TemplateName pgtype.Text         `json:"template_name"`
	TemplateIcon pgtype.Text         `json:"template_icon"`
}

func (api *API) GetDeployment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse deployment id")
		return
	}

	deployment, err := api.DB.GetUserDeployment(r.Context(), db.GetUserDeploymentParams{ID: id, UserID: uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa")}) // TODO: get user id from auth
	if err != nil {
		ErrorResponse(w, r, err, http.StatusNotFound, "Failed to get deployment")
		return
	}

	render.JSON(w, r, DeploymentResponse(deployment))
}

func (api *API) ListDeployments(w http.ResponseWriter, r *http.Request) {
	deployments, err := api.DB.ListUserDeployments(r.Context(), uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa")) // TODO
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

func (api *API) getDeploymentFromURL(w http.ResponseWriter, r *http.Request) (uuid.UUID, db.Deployment, error) {
	// Get ID
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse deployment id")
		return uuid.UUID{}, db.Deployment{}, err
	}

	// Get deployment from DB
	deployment, err := api.DB.GetDeployment(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusNotFound, "Failed to get deployment")
		return uuid.UUID{}, db.Deployment{}, err
	}

	return id, deployment, nil
}

func (api *API) getDeploymentAndTemplateFromURL(w http.ResponseWriter, r *http.Request) (uuid.UUID, db.GetDeploymentAndTemplateRow, error) {
	// Get ID
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse deployment id")
		return uuid.UUID{}, db.GetDeploymentAndTemplateRow{}, err
	}

	// Get deployment from DB
	deployment, err := api.DB.GetDeploymentAndTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusNotFound, "Failed to get deployment")
		return uuid.UUID{}, db.GetDeploymentAndTemplateRow{}, err
	}

	return id, deployment, nil
}

func (api *API) DeleteDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	id, deployment, err := api.getDeploymentFromURL(w, r)
	if err != nil {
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
		Vmid:         deployment.Vmid,
		Type:         string(tasks.TaskTypeDestroy),
		Stage:        string(tasks.TaskStageStop),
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

	api.EventManager.Create(
		events.EventTypeDeploymentDeleted,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO deleted deployment %s (VMID %d)", deployment.ID, deployment.Vmid),
	)

	w.WriteHeader(http.StatusNoContent)
}

func (api *API) StopDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	id, deployment, err := api.getDeploymentFromURL(w, r)
	if err != nil {
		return
	}

	// Stop VM in Proxmox
	stopTask, err := api.ProxClient.StopVM(int(deployment.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to stop deployment")
		return
	}

	// Create task in DB
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(stopTask.UPID),
		Vmid:         deployment.Vmid,
		Type:         string(tasks.TaskTypeStop),
		Stage:        string(tasks.TaskStageNone),
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create stop task")
		return
	}

	api.EventManager.Create(
		events.EventTypeDeploymentStopped,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO stopped deployment %s (VMID %d)", deployment.ID, deployment.Vmid),
	)

	w.WriteHeader(http.StatusNoContent)
}

func (api *API) StartDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	id, deployment, err := api.getDeploymentFromURL(w, r)
	if err != nil {
		return
	}

	// Start VM in Proxmox
	startTask, err := api.ProxClient.StartVM(int(deployment.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to start deployment")
		return
	}

	// Create task in DB
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(startTask.UPID),
		Vmid:         deployment.Vmid,
		Type:         string(tasks.TaskTypeStart),
		Stage:        string(tasks.TaskStageNone),
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create start task")
		return
	}

	api.EventManager.Create(
		events.EventTypeDeploymentStarted,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO started deployment %s (VMID %d)", deployment.ID, deployment.Vmid),
	)

	w.WriteHeader(http.StatusNoContent)
}

func (api *API) RestartDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	id, deployment, err := api.getDeploymentFromURL(w, r)
	if err != nil {
		return
	}

	// Restart VM in Proxmox
	restartTask, err := api.ProxClient.RestartVM(int(deployment.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to restart deployment")
		return
	}

	// Create task in DB
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(restartTask.UPID),
		Vmid:         deployment.Vmid,
		Type:         string(tasks.TaskTypeRestart),
		Stage:        string(tasks.TaskStageNone),
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create restart task")
		return
	}

	api.EventManager.Create(
		events.EventTypeDeploymentRestarted,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO restarted deployment %s (VMID %d)", deployment.ID, deployment.Vmid),
	)

	w.WriteHeader(http.StatusNoContent)
}

func (api *API) SuspendDeployment(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	id, deployment, err := api.getDeploymentFromURL(w, r)
	if err != nil {
		return
	}

	// Suspend VM in Proxmox
	restartTask, err := api.ProxClient.SuspendVM(int(deployment.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to suspend deployment")
		return
	}

	// Create task in DB
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(restartTask.UPID),
		Vmid:         deployment.Vmid,
		Type:         string(tasks.TaskTypeSuspend),
		Stage:        string(tasks.TaskStageNone),
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create suspend task")
		return
	}

	api.EventManager.Create(
		events.EventTypeDeploymentSuspended,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO suspended deployment %s (VMID %d)", deployment.ID, deployment.Vmid),
	)

	w.WriteHeader(http.StatusNoContent)
}
