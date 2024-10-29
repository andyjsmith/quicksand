package api

import (
	"net/http"

	"github.com/andyjsmith/quicksand/agent/system"
	"github.com/go-chi/render"
)

func GetSystemInfo(w http.ResponseWriter, r *http.Request) {
	render.JSON(w, r, system.Info(r.Context()))
}

func GetSystemStats(w http.ResponseWriter, r *http.Request) {
	render.JSON(w, r, system.Stats(r.Context()))
}

func GetSystemProcesses(w http.ResponseWriter, r *http.Request) {
	procs, err := system.Processes(r.Context())
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get processes")
		return
	}
	render.JSON(w, r, procs)
}
