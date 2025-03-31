package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/andyjsmith/quicksand/agent/config"
	"github.com/andyjsmith/quicksand/agent/files"
	"github.com/go-chi/render"
)

// ListFiles returns a list of files in the given directory
func ListFiles(w http.ResponseWriter, r *http.Request) {
	if config.Get().SharedFilesDir == "" {
		ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
		return
	}

	filesList, err := files.ListFiles(config.Get().SharedFilesDir)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list files")
		return
	}

	render.JSON(w, r, filesList)
}

func GetFile(w http.ResponseWriter, r *http.Request) {
	if config.Get().SharedFilesDir == "" {
		ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
		return
	}

	filename := r.PathValue("name")
	if filename == "" {
		ErrorResponse(w, r, errors.New("file is required"), http.StatusBadRequest, "File is required")
		return
	}

	// Check if the file is in the shared files directory
	// The better way would be to use a secure filepath function,
	// but go doesn't have that yet (https://github.com/golang/go/issues/67002)
	items, err := os.ReadDir(config.Get().SharedFilesDir)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list files")
		return
	}

	for _, item := range items {
		itemInfo, err := item.Info()
		if err != nil {
			continue
		}

		if itemInfo.IsDir() {
			continue
		}

		if item.Name() != filename {
			continue
		}

		http.ServeFile(w, r, filepath.Join(config.Get().SharedFilesDir, item.Name()))
		return
	}

	ErrorResponse(w, r, errors.New("file not found"), http.StatusNotFound, "File not found")
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if config.Get().SharedFilesDir == "" {
		ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to read file")
		return
	}
	defer file.Close()

	filename := strings.ReplaceAll(header.Filename, string(filepath.Separator), "")

	if filename == "" {
		ErrorResponse(w, r, errors.New("file is required"), http.StatusBadRequest, "File is required")
		return
	}

	// Open file handle on disk to write to
	filePath := filepath.Join(config.Get().SharedFilesDir, filename)
	f, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE, 0o666)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer f.Close()

	_, err = io.Copy(f, file)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to write file")
		return
	}

	render.Status(r, http.StatusCreated)
}
