package api

import (
	"net/http"
	"runtime/debug"

	"github.com/go-chi/render"
)

type VersionResponse struct {
	Version string `json:"version"`
}

func GetVersion(w http.ResponseWriter, r *http.Request) {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		render.JSON(w, r, VersionResponse{Version: "unknown"})
	}

	if bi.Main.Version == "" {
		bi.Main.Version = "(devel)"
	}

	render.JSON(w, r, VersionResponse{Version: bi.Main.Version})
}
