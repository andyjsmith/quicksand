package api

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/kdungs/zip"
)

// ListFiles returns a list of files in the shared directory
func (api *API) ListFiles(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	_, deployment, err := api.getDeploymentAndTemplateFromURL(w, r)
	if err != nil {
		return
	}

	ipAddress, err := api.ProxClient.GetIPAddressForVMID(int(deployment.Vmid), deployment.Template.Iface)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get IP address")
		return
	}

	// Build the agent request
	agentReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://"+ipAddress+":8082/api/v1/files/list", nil)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to build agent request")
		return
	}

	// Request the list from the agent
	agentResp, err := (&http.Client{Timeout: 5 * time.Second}).Do(agentReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			ErrorResponse(w, r, err, http.StatusServiceUnavailable, "request to agent timed out")
		} else {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "failed to list files from agent")
		}
		return
	}

	if agentResp.StatusCode < 200 || agentResp.StatusCode >= 400 {
		ErrorResponse(w, r, errors.New("agent returned "+agentResp.Status), http.StatusInternalServerError, "Received an error from the agent")
		return
	}

	body, err := io.ReadAll(agentResp.Body)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list file")
		return
	}
	// Body is json, so just pass it directly
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// GetFile returns the contents of the file in the shared directory named `name`
func (api *API) GetFile(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	_, deployment, err := api.getDeploymentAndTemplateFromURL(w, r)
	if err != nil {
		return
	}

	name := r.FormValue("name")
	if name == "" {
		ErrorResponse(w, r, errors.New("name is required"), http.StatusBadRequest, "Name is required")
		return
	}

	useEncryption := r.FormValue("encrypted") == "true"

	ipAddress, err := api.ProxClient.GetIPAddressForVMID(int(deployment.Vmid), deployment.Template.Iface)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get IP address")
		return
	}

	// Build the agent request
	agentReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://"+ipAddress+":8082/api/v1/files/download", nil)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to build agent request")
		return
	}

	// Set the agent request name to what was given in our request
	query := agentReq.URL.Query()
	query.Set("name", name)
	agentReq.URL.RawQuery = query.Encode()

	// Request the file from the agent
	agentResp, err := http.DefaultClient.Do(agentReq)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to download file")
		return
	}

	if agentResp.StatusCode < 200 || agentResp.StatusCode >= 400 {
		ErrorResponse(w, r,
			errors.New("agent returned "+agentResp.Status+" when requesting "+agentReq.URL.String()),
			http.StatusInternalServerError,
			"Received an error from the agent")
		return
	}
	defer agentResp.Body.Close()

	// Copy the last modified from the agent response
	w.Header().Set("Last-Modified", agentResp.Header.Get("Last-Modified"))

	// Default write target is the raw response writer
	var target io.Writer = w

	if useEncryption {
		// Encrypt the file to a zip
		_, dispoParams, err := mime.ParseMediaType(agentResp.Header.Get("Content-Disposition"))
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to parse filename in agent response")
			return
		}
		// Get the file name from the agent, which added a .zip, so that the internal .zip has the extension
		disposition := mime.FormatMediaType("attachment", map[string]string{"filename": dispoParams["filename"]})
		w.Header().Set("Content-Disposition", disposition)
		w.Header().Set("Content-Type", "application/zip")

		// Create a new zip writer that writes to the raw response
		z := zip.NewWriter(w)
		defer z.Close()

		// Encrypt the file into the zip stream
		encryptWriter, err := z.Encrypt(dispoParams["filename"], "infected", zip.AES256Encryption)
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create encrypted zip")
			return
		}
		// Change the write target to be the encrypted zip
		target = encryptWriter
	} else {
		// Not encrypting, just copy all the headers from the agent response
		w.Header().Set("Content-Disposition", agentResp.Header.Get("Content-Disposition"))
		w.Header().Set("Content-Type", agentResp.Header.Get("Content-Type"))
		w.Header().Set("Content-Length", agentResp.Header.Get("Content-Length"))
	}

	// Send the actual results
	_, err = io.Copy(target, agentResp.Body)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to download file")
		return
	}
}

// UploadFile uploads a file into the shared directory
func (api *API) UploadFile(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	_, deployment, err := api.getDeploymentAndTemplateFromURL(w, r)
	if err != nil {
		return
	}

	ipAddress, err := api.ProxClient.GetIPAddressForVMID(int(deployment.Vmid), deployment.Template.Iface)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "failed to get IP address")
		return
	}

	// Parse required headers
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/octet-stream" {
		ErrorResponse(w, r, nil, http.StatusBadRequest, "invalid Content-Type")
		return
	}

	filename := r.Header.Get("X-Quicksand-Filename")
	if filename == "" {
		ErrorResponse(w, r, nil, http.StatusBadRequest, "filename is required")
		return
	}

	// Create the outgoing POST request
	agentReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://"+ipAddress+":8082/api/v1/files/upload", r.Body)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to build agent request")
		return
	}

	// Set headers from the server request
	agentReq.Header.Set("Content-Type", "application/octet-stream")
	agentReq.Header.Set("X-Quicksand-Filename", filename)

	// Send the request
	agentResp, err := http.DefaultClient.Do(agentReq)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to upload file")
		return
	}
	defer agentResp.Body.Close()

	if agentResp.StatusCode < 200 || agentResp.StatusCode >= 400 {
		ErrorResponse(w, r,
			nil,
			agentResp.StatusCode,
			"error status "+agentResp.Status+" when uploading file to agent")
		return
	}
}
