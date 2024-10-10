package api

import (
	"net/http"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/go-chi/render"
)

type EventInfo struct {
	db.Event
	TypeString string `json:"type_string"`
}

func (api *API) GetEvents(w http.ResponseWriter, r *http.Request) {
	allEvents, err := api.DB.GetAllEvents(r.Context())
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get events")
		return
	}

	eventsWithInfo := make([]EventInfo, len(allEvents))
	for i, e := range allEvents {
		eventsWithInfo[i] = EventInfo{e, events.EventType(e.Type).String()}
	}

	render.JSON(w, r, eventsWithInfo)
}
