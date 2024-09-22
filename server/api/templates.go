package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type TemplateSanitized struct {
	ID          uuid.UUID        `json:"id"`
	Enabled     bool             `json:"enabled"`
	Vmid        int32            `json:"-"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Software    []string         `json:"software"`
	Icon        string           `json:"icon"`
	Color       string           `json:"color"`
	Iface       string           `json:"-"`
	Username    string           `json:"-"`
	Password    string           `json:"-"`
	CreatedAt   pgtype.Timestamp `json:"created_at"`
	CreatedBy   uuid.UUID        `json:"created_by"`
}

func (api *API) GetTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := api.DB.ListTemplates(r.Context())

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get templates from the database")
		return
	}

	// Remove internal fields
	d := make([]TemplateSanitized, len(templates))
	for i, template := range templates {
		d[i] = TemplateSanitized(template)
	}

	render.JSON(w, r, d)
}

func (api *API) GetTemplateSanitized(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id, it must be a uuid")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template")
		return
	}

	render.JSON(w, r, TemplateSanitized(template))
}

func (api *API) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id, it must be a uuid")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template")
		return
	}

	render.JSON(w, r, db.Template(template))
}

func (api *API) DeployTemplate(w http.ResponseWriter, r *http.Request) {
	// Parse template id
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id, it must be a uuid")
		return
	}

	// Get template from DB
	template, err := api.DB.GetTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	// Get VM for template from Proxmox
	vm, err := api.ProxClient.Node.VirtualMachine(r.Context(), int(template.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template VM, it may be missing from the instance")
		return
	}

	// Clone VM
	newVmid, task, err := api.ProxClient.Clone(vm)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to clone template VM")
		return
	}

	// Wait a second for clone to complete, saves a client request if clone is fast
	time.Sleep(time.Second)
	err = task.Ping(r.Context())
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get clone task status")
		return
	}

	slog.Info("Cloned VM " + strconv.Itoa(newVmid) + " from template " + strconv.Itoa(int(template.Vmid)))

	// Add deployment to DB
	deployment, err := api.DB.CreateDeployment(r.Context(), db.CreateDeploymentParams{
		UserID:     uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa"), // TODO
		TemplateID: template.ID,
		Vmid:       int32(newVmid),
		// TaskID:     string(task.UPID),
		Successful: task.IsSuccessful,
		Completed:  task.IsCompleted,
		Status:     db.DeploymentStatusDeploying,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to commit deployment to database")
		return
	}

	api.EventManager.Create(
		events.EventTypeDeploymentCreated,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO created deployment %s (VMID %d)", deployment.ID, newVmid),
	)

	// If deploy has finished, start the VM
	if deployment.Successful && deployment.Completed {
		// Get the new VM from Proxmox
		newvm, err := api.ProxClient.Node.VirtualMachine(r.Context(), newVmid)
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get the cloned VM")
			return
		}

		// Start the new VM
		task, err = newvm.Start(r.Context())
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to start the cloned VM")
			return
		}

		// Update deployment in DB
		deployment, err = api.DB.UpdateDeployment(r.Context(), db.UpdateDeploymentParams{
			ID:         deployment.ID,
			Status:     db.DeploymentStatusStarting,
			Successful: false,
			Completed:  false,
		})

		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to update deployment in database")
			return
		}
	}

	// Add task to DB (task.UPID is deployment task or start task depending on deployment status from above)
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: deployment.ID,
		Upid:         string(task.UPID),
		Vmid:         int32(newVmid),
		Type:         db.TaskTypeDeploy,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to commit task to database")
		return
	}

	render.JSON(w, r, DeploymentResponse(deployment))
}

func (api *API) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	// Parse template id
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse template id, it must be a uuid")
		return
	}

	// Try to decode the request body JSON as a Template
	var template db.Template

	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse request body")
		return
	}

	// Get template from DB
	_, err = api.DB.GetTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	// Update template in DB
	template, err = api.DB.UpdateTemplate(r.Context(), db.UpdateTemplateParams{
		ID:          id,
		Name:        template.Name,
		Vmid:        template.Vmid,
		Description: template.Description,
		Software:    template.Software,
		Icon:        template.Icon,
		Color:       template.Color,
		Iface:       template.Iface,
		Username:    template.Username,
		Password:    template.Password,
		Enabled:     template.Enabled,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to update template in database")
		return
	}

	api.EventManager.Create(
		events.EventTypeTemplateModified,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO updated template %s (VMID %d)", template.ID, template.Vmid),
	)

	render.JSON(w, r, TemplateSanitized(template))
}
