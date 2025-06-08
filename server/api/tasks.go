package api

import (
	"net/http"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

func (api *API) GetUserTasks(w http.ResponseWriter, r *http.Request) {
	// TODO: authentication, only allow admins or the current user
	var tasks []db.Task
	var listErr error

	if rawUserId := r.FormValue("userId"); rawUserId != "" {
		userId, err := uuid.Parse(rawUserId)
		if err != nil {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse userId, it must be a uuid")
			return
		}

		tasks, listErr = api.DB.ListUserTasks(r.Context(), userId)
	} else {
		tasks, listErr = api.DB.ListTasks(r.Context())
	}

	if listErr != nil {
		ErrorResponse(w, r, listErr, http.StatusInternalServerError, "Failed to get tasks from the database")
		return
	}

	if tasks == nil {
		render.JSON(w, r, make([]db.Task, 0))
	} else {
		render.JSON(w, r, tasks)
	}
}
