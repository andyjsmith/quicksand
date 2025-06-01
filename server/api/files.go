package api

import (
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/kdungs/zip"
)

// ListFiles returns a list of files in the given directory, or the shared directory if not specified
func (api *API) ListFiles(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	_, deployment, err := api.getDeploymentAndTemplateFromURL(w, r)
	if err != nil {
		return
	}

	path := r.FormValue("path")

	ipAddress, err := api.ProxClient.GetIPAddressForVMID(int(deployment.Vmid), deployment.Template.Iface)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get IP address")
		return
	}

	resp, err := http.Get("http://" + ipAddress + ":8082/api/v1/files/list" + path)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list file")
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		ErrorResponse(w, r, errors.New("agent returned "+resp.Status), http.StatusInternalServerError, "Received an error from the agent")
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list file")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// GetFile returns the contents of the file specified by `path` or the file in the shared directory named `name`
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

	resp, err := http.Get("http://" + ipAddress + ":8082/api/v1/files/download?name=" + name)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to download file")
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		ErrorResponse(w, r, errors.New("agent returned "+resp.Status), http.StatusInternalServerError, "Received an error from the agent")
		return
	}
	w.Header().Set("Last-Modified", resp.Header.Get("Last-Modified"))

	defer resp.Body.Close()

	var target io.Writer = w
	if useEncryption {
		disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name + ".zip"})
		w.Header().Set("Content-Disposition", disposition)
		w.Header().Set("Content-Type", "application/zip")

		z := zip.NewWriter(w)
		defer z.Close()
		encryptWriter, err := z.Encrypt(name, "infected", zip.AES256Encryption)
		if err != nil {
			ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to create encrypted zip")
			return
		}
		target = encryptWriter
	} else {
		w.Header().Set("Content-Disposition", resp.Header.Get("Content-Disposition"))
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Content-Length", resp.Header.Get("Content-Length"))
	}

	_, err = io.Copy(target, resp.Body)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to download file")
		return
	}
}

// UploadFile uploads a file into the specified directory, or the shared directory if not specified
func (api *API) UploadFile(w http.ResponseWriter, r *http.Request) {

}
