package api

import (
	"context"
	"fmt"
	"net/http"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/tasks"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/luthermonson/go-proxmox"
)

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

	render.JSON(w, r, deployment)
}

func (api *API) ListDeployments(w http.ResponseWriter, r *http.Request) {
	deployments, err := api.DB.ListUserDeployments(r.Context(), uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa")) // TODO
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get deployments")
		return
	}
	if deployments == nil {
		// We don't want to return nil here, but instead an empty array
		deployments = make([]db.ListUserDeploymentsRow, 0)
	}

	render.JSON(w, r, deployments)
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

type DeploymentAction string

const (
	DeploymentActionStop    DeploymentAction = "stop"
	DeploymentActionStart   DeploymentAction = "start"
	DeploymentActionRestart DeploymentAction = "restart"
	DeploymentActionSuspend DeploymentAction = "suspend"
	DeploymentActionDelete  DeploymentAction = "delete"
)

func (api *API) runDeploymentAction(ctx context.Context, action DeploymentAction, vmID string) error {
	// Get ID
	id, err := uuid.Parse(vmID)
	if err != nil {
		return err
	}

	// Get deployment from DB
	deployment, err := api.DB.GetDeployment(ctx, id)
	if err != nil {
		return err
	}

	var taskType tasks.TaskType
	var taskStage = tasks.TaskStageNone
	var callable func(uuid.UUID) (*proxmox.Task, error)
	switch action {
	case DeploymentActionStop:
		taskType = tasks.TaskTypeStop
		callable = api.ProxClient.StopVM
	case DeploymentActionStart:
		// TODO: No way to resume a VM with go-proxmox, submit PR
		taskType = tasks.TaskTypeStart
		callable = api.ProxClient.StartVM
	case DeploymentActionRestart:
		taskType = tasks.TaskTypeRestart
		callable = api.ProxClient.RestartVM
	case DeploymentActionSuspend:
		taskType = tasks.TaskTypeSuspend
		callable = api.ProxClient.SuspendVM
	case DeploymentActionDelete:
		taskType = tasks.TaskTypeDestroy
		callable = api.ProxClient.StopVM
		taskStage = tasks.TaskStageStop
	}

	// Perform action in Proxmox
	task, err := callable(deployment.ID)
	if err != nil {
		return err
	}

	// Create task in DB
	_, err = api.DB.CreateTask(ctx, db.CreateTaskParams{
		DeploymentID: id,
		Upid:         string(task.UPID),
		Type:         string(taskType),
		Stage:        string(taskStage),
	})
	if err != nil {
		return err
	}

	api.EventManager.Create(
		events.EventTypeDeploymentRestarted,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO ran "+string(action)+" on deployment %s (%s)", deployment.Name, deployment.ID),
	)

	return nil
}

func (api *API) StopDeployment(w http.ResponseWriter, r *http.Request) {
	err := api.runDeploymentAction(r.Context(), DeploymentActionStop, chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to stop deployment")
	}
}

func (api *API) StartDeployment(w http.ResponseWriter, r *http.Request) {
	err := api.runDeploymentAction(r.Context(), DeploymentActionStart, chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to start deployment")
	}
}

func (api *API) RestartDeployment(w http.ResponseWriter, r *http.Request) {
	err := api.runDeploymentAction(r.Context(), DeploymentActionRestart, chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to restart deployment")
	}
}

func (api *API) SuspendDeployment(w http.ResponseWriter, r *http.Request) {
	err := api.runDeploymentAction(r.Context(), DeploymentActionSuspend, chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to suspend deployment")
	}
}

func (api *API) DeleteDeployment(w http.ResponseWriter, r *http.Request) {
	err := api.runDeploymentAction(r.Context(), DeploymentActionDelete, chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete deployment")
		return
	}

	// Delete deployment from DB
	err = api.DB.DeleteDeployment(r.Context(), uuid.MustParse(chi.URLParam(r, "id")))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete deployment from database")
	}
}
