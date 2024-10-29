package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"time"

	"github.com/go-chi/render"
)

type execParams struct {
	Program         string   `json:"program"`
	Args            []string `json:"args"`
	Timeout         uint     `json:"timeout"` // in seconds
	NoWait          bool     `json:"noWait"`
	OutputPlaintext bool     `json:"outputPlaintext"`
}

type execResult struct {
	Output string `json:"output"`
	Exit   int    `json:"exit"`
}

const maxTimeout = 60 // in seconds
const waitDelay = 5 * time.Second

func ExecCommand(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)

	var params execParams
	err := decoder.Decode(&params)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to parse request body")
		return
	}

	if params.Program == "" {
		ErrorResponse(w, r, errors.New("program is required"), http.StatusBadRequest, "Program is required")
		return
	}

	// Limit timeout to maximum allowed, or default to it if 0 or not set
	if params.Timeout == 0 || params.Timeout > maxTimeout {
		params.Timeout = maxTimeout
	}

	if params.NoWait {
		cmd := exec.Command(params.Program, params.Args...)
		err = cmd.Start()
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to start program")
			return
		}
		err = cmd.Process.Release()
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to release process")
			return
		}
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(params.Timeout)*time.Second)
		defer cancel()

		cmd := exec.CommandContext(ctx, params.Program, params.Args...)
		cmd.WaitDelay = waitDelay
		// cmd.Dir = "/" TODO

		if cmd.Stdout != nil || cmd.Stderr != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Stdout or stderr already set")
			return
		}
		var b bytes.Buffer
		cmd.Stdout = &b
		cmd.Stderr = &b
		if err := cmd.Start(); err != nil {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to start program: "+err.Error())
			return
		}

		_ = cmd.Wait()
		render.JSON(w, r, execResult{Output: b.String(), Exit: cmd.ProcessState.ExitCode()})
	}
}

func ExecShell(w http.ResponseWriter, r *http.Request) {
	// TODO
}
