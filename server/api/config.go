package api

import (
	"net/http"

	"github.com/andyjsmith/quicksand/internal/config"
	"github.com/go-chi/render"
)

func (api *API) GetConfig(w http.ResponseWriter, r *http.Request) {
	cfg := config.Get()
	render.JSON(w, r, cfg)
}
