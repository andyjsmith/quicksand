package api

import (
	"net/http"
	"strconv"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/go-chi/render"
)

type EventInfo struct {
	db.QueryEventsRow
	TypeString string `json:"type_string"`
}

type GetEventsResponse struct {
	Events []EventInfo `json:"events"`
	Total  int32       `json:"total"`
	Offset int32       `json:"offset"`
}

const PostgresMinTimestamp = -210866803200
const PostgresMaxTimestamp = 9224318015999
const MaxLimit = 1000

func (api *API) GetEvents(w http.ResponseWriter, r *http.Request) {
	params := db.QueryEventsParams{
		Offset: 0,
		Limit:  MaxLimit,
		After:  PostgresMinTimestamp,
		Before: PostgresMaxTimestamp,
	}

	if limit := r.FormValue("limit"); limit != "" {
		if limitInt, err := strconv.Atoi(limit); err == nil {
			params.Limit = int32(limitInt)
			if params.Limit > MaxLimit {
				params.Limit = MaxLimit
			}
		} else {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse limit")
			return
		}
	}
	if offset := r.FormValue("offset"); offset != "" {
		if offsetInt, err := strconv.Atoi(offset); err == nil {
			params.Offset = int32(offsetInt)
		} else {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse offset")
			return
		}
	}
	if after := r.FormValue("after"); after != "" {
		if afterInt, err := strconv.ParseInt(after, 10, 64); err == nil {
			params.After = afterInt
		} else {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse after")
			return
		}
	}

	if before := r.FormValue("before"); before != "" {
		if beforeInt, err := strconv.ParseInt(before, 10, 64); err == nil {
			params.Before = beforeInt
		} else {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse before")
			return
		}
	}

	results, err := api.DB.QueryEvents(r.Context(), params)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get events")
		return
	}

	total, err := api.DB.CountEvents(r.Context(), db.CountEventsParams{After: params.After, Before: params.Before})

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to count events")
		return
	}

	eventsWithInfo := make([]EventInfo, len(results))
	for i, e := range results {
		eventsWithInfo[i] = EventInfo{e, events.EventType(e.Type).String()}
	}

	render.JSON(w, r, GetEventsResponse{eventsWithInfo, int32(total), params.Offset})
}
