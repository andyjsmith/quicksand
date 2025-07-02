package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/tasks"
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
	Subtitle    string           `json:"subtitle"`
	Description string           `json:"description"`
	Software    []string         `json:"software"`
	Icon        string           `json:"icon"`
	Iface       string           `json:"-"`
	Username    string           `json:"-"`
	Password    string           `json:"-"`
	CreatedAt   pgtype.Timestamp `json:"created_at"`
	CreatedBy   uuid.UUID        `json:"created_by"`
}

type TemplateEdit struct {
	Enabled     bool     `json:"enabled"`
	Vmid        int32    `json:"vmid"`
	Name        string   `json:"name"`
	Subtitle    string   `json:"subtitle"`
	Description string   `json:"description"`
	Software    []string `json:"software"`
	Icon        string   `json:"icon"`
	Iface       string   `json:"iface"`
	Username    string   `json:"username"`
	Password    string   `json:"password"`
}

func (api *API) ListTemplates(w http.ResponseWriter, r *http.Request) {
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

func (api *API) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse template id, it must be a uuid")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template")
		return
	}

	render.JSON(w, r, TemplateSanitized(template))
}

func (api *API) ListTemplatesAdmin(w http.ResponseWriter, r *http.Request) {
	templates, err := api.DB.ListTemplates(r.Context())

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get templates from the database")
		return
	}

	render.JSON(w, r, templates)
}

func (api *API) GetTemplateAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse template id, it must be a uuid")
		return
	}

	template, err := api.DB.GetTemplate(r.Context(), id)

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template")
		return
	}

	render.JSON(w, r, template)
}

func (api *API) DeployTemplate(w http.ResponseWriter, r *http.Request) {
	// Parse template id
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse template id, it must be a uuid")
		return
	}

	network := r.FormValue("network")
	if network == "" {
		// Internet is the default
		network = "internet"
	}

	if !api.ValidateNetwork(network) {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Invalid network")
		return
	}

	// Get template from DB
	template, err := api.DB.GetTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	name := r.FormValue("name")
	if name == "" {
		name = template.Name
	}

	// Get VM for template from Proxmox
	vm, err := api.ProxClient.Node.VirtualMachine(r.Context(), int(template.Vmid))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template VM, it may be missing from the instance")
		return
	}

	// Create a new UUID for the VM
	deploymentId := uuid.New()

	// Clone VM
	newVmid, proxTask, err := api.ProxClient.Clone(vm, deploymentId)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to clone template VM")
		return
	}

	slog.Info("Cloned VM " + strconv.Itoa(newVmid) + " from template " + strconv.Itoa(int(template.Vmid)))

	// Add deployment to DB
	deployment, err := api.DB.CreateDeployment(r.Context(), db.CreateDeploymentParams{
		ID:         deploymentId,
		UserID:     uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa"), // TODO
		TemplateID: template.ID,
		Name:       name,
		// TaskID:     string(task.UPID),
		Successful: false,
		Completed:  false,
		Status:     db.DeploymentStatusDeploying,
		Network:    network,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to commit deployment to database")
		return
	}

	// Add task to DB (task.UPID is deployment task or start task depending on deployment status from above)
	_, err = api.DB.CreateTask(r.Context(), db.CreateTaskParams{
		DeploymentID: deployment.ID,
		UserID:       uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa"), // TODO
		Upid:         string(proxTask.UPID),
		Type:         string(tasks.TaskTypeDeploy),
		Stage:        string(tasks.TaskStageClone),
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to commit task to database")
		return
	}

	// TODO
	api.EventManager.Create(
		events.EventTypeDeploymentCreated,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO created deployment %s (VMID %d)", deployment.ID, newVmid),
	)

	render.JSON(w, r, DeploymentResponse(deployment))
}

func validateTemplate(template TemplateEdit) error {
	if template.Name == "" {
		return fmt.Errorf("name is required")
	}
	if template.Vmid == 0 {
		return fmt.Errorf("vmid is required")
	}
	if template.Iface == "" {
		return fmt.Errorf("iface is required")
	}
	return nil
}

func (api *API) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	// Parse template id
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse template id, it must be a uuid")
		return
	}

	// Try to decode the request body JSON as a Template
	var template TemplateEdit

	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse request body")
		return
	}

	// Get template from DB to make sure it exists
	_, err = api.DB.GetTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get template.")
		return
	}

	err = validateTemplate(template)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, fmt.Sprintf("Invalid template, %s", err.Error()))
		return
	}

	// Update template in DB
	updatedTemplate, err := api.DB.UpdateTemplate(r.Context(), db.UpdateTemplateParams{
		ID:          id,
		Name:        template.Name,
		Vmid:        template.Vmid,
		Description: template.Description,
		Subtitle:    template.Subtitle,
		Software:    template.Software,
		Icon:        template.Icon,
		Iface:       template.Iface,
		Username:    template.Username,
		Password:    template.Password,
		Enabled:     template.Enabled,
	})
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to update template in database")
		return
	}

	// TODO
	api.EventManager.Create(
		events.EventTypeTemplateModified,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO updated template %s (VMID %d)", updatedTemplate.ID, updatedTemplate.Vmid),
	)

	render.JSON(w, r, TemplateSanitized(updatedTemplate))
}

func (api *API) NewTemplate(w http.ResponseWriter, r *http.Request) {
	// Try to decode the request body JSON as a Template
	var template TemplateEdit

	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse request body")
		return
	}

	err := validateTemplate(template)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, fmt.Sprintf("Invalid template, %s", err.Error()))
		return
	}

	createdTemplate, err := api.DB.CreateTemplate(r.Context(), db.CreateTemplateParams{
		Enabled:     template.Enabled,
		Vmid:        template.Vmid,
		Name:        template.Name,
		Subtitle:    template.Subtitle,
		Description: template.Description,
		Software:    template.Software,
		Icon:        template.Icon,
		Iface:       template.Iface,
		Username:    template.Username,
		Password:    template.Password,
		CreatedBy:   uuid.MustParse("38de6de7-322c-4b44-8d00-56476b13c1fa"), // TODO
	})

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create template in database")
		return
	}

	// TODO
	api.EventManager.Create(
		events.EventTypeTemplateCreated,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO created template %s (VMID %d)", createdTemplate.ID, createdTemplate.Vmid),
	)

	render.JSON(w, r, TemplateSanitized(createdTemplate))
}

func (api *API) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	// Parse template id
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse template id, it must be a uuid")
		return
	}

	err = api.DB.DeleteTemplate(r.Context(), id)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to delete template from database")
		return
	}

	// TODO
	api.EventManager.Create(
		events.EventTypeTemplateCreated,
		uuid.MustParse("00000000-0000-4000-0000-000000000000"),
		fmt.Sprintf("User TODO deleted template %s", id),
	)

	w.WriteHeader(http.StatusNoContent)
}
