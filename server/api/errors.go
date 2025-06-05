package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/render"
)

type ErrResponse struct {
	Err            error  `json:"-"`     // low-level runtime error
	HTTPStatusCode int    `json:"-"`     // http response status code
	StatusText     string `json:"error"` // user-level status message
}

func (e *ErrResponse) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.HTTPStatusCode)
	return nil
}

func ErrorResponse(w http.ResponseWriter, r *http.Request, err error, status int, msg string) {
	if err == nil {
		err = errors.New(msg)
	}
	slog.Error(msg + ": " + err.Error())
	_ = render.Render(w, r, &ErrResponse{Err: err, HTTPStatusCode: status, StatusText: msg})
}
