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
	Program    string   `json:"program"`
	Args       []string `json:"args"`
	Cwd        string   `json:"cwd"`
	Timeout    uint     `json:"timeout"` // in milliseconds
	NoWait     bool     `json:"noWait"`
	JoinOutput bool     `json:"joinOutput"`
}

type execResult struct {
	ExitCode int    `json:"exitCode"`
	TimedOut bool   `json:"timedOut"`
	Output   string `json:"output"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

const maxTimeout = 60_000 // in milliseconds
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
		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(params.Timeout)*time.Millisecond)
		defer cancel()

		cmd := exec.CommandContext(ctx, params.Program, params.Args...)
		cmd.WaitDelay = waitDelay
		cmd.Dir = params.Cwd

		if cmd.Stdout != nil || cmd.Stderr != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Stdout or stderr already set")
			return
		}

		var joinedOutput bytes.Buffer
		var stdout bytes.Buffer
		var stderr bytes.Buffer

		if params.JoinOutput {
			cmd.Stdout = &joinedOutput
			cmd.Stderr = &joinedOutput
		} else {
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
		}
		if err := cmd.Start(); err != nil {
			ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to start program: "+err.Error())
			return
		}

		_ = cmd.Wait()
		render.JSON(w, r, execResult{
			ExitCode: cmd.ProcessState.ExitCode(),
			TimedOut: ctx.Err() != nil, // slight race here if process completes just before timeout is reached
			Output:   joinedOutput.String(),
			Stdout:   stdout.String(),
			Stderr:   stderr.String(),
		})
	}
}

func ExecShell(w http.ResponseWriter, r *http.Request) {
	// TODO
}
