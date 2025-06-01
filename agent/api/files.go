package api

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/andyjsmith/quicksand/agent/config"
	"github.com/andyjsmith/quicksand/agent/files"
	"github.com/go-chi/render"
)

// ListFiles returns a list of files in the given directory, or the shared directory if not specified
func ListFiles(w http.ResponseWriter, r *http.Request) {
	path := r.FormValue("path")
	if path == "" {
		path = config.Get().SharedFilesDir
		if path == "" {
			ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
			return
		}
	}

	// Make sure path exists
	stat, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			ErrorResponse(w, r, errors.New("directory not found"), http.StatusNotFound, "directory not found")
			return
		}

		ErrorResponse(w, r, err, http.StatusInternalServerError, "Unknown error while checking directory")
		return
	}

	// Make sure it is a directory, not file
	if !stat.IsDir() {
		ErrorResponse(w, r, errors.New("path is not a directory"), http.StatusNotFound, "path is not a directory")
		return
	}

	filesList, err := files.ListFiles(path)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to list files")
		return
	}

	render.JSON(w, r, filesList)
}

// GetFile returns the contents of the file specified by `path` or the file in the shared directory named `name`
func GetFile(w http.ResponseWriter, r *http.Request) {
	if config.Get().SharedFilesDir == "" {
		ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
		return
	}

	path := r.FormValue("path")
	if path == "" {
		name := r.FormValue("name")
		if name == "" {
			ErrorResponse(w, r, errors.New("file or path is required"), http.StatusBadRequest, "File or path is required")
			return
		}

		// If specified via name, the better way would be to use a secure filepath function,
		// but go doesn't have that yet (https://github.com/golang/go/issues/67002)
		path = filepath.Join(config.Get().SharedFilesDir, name)
	}

	// Make sure file exists
	stat, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			ErrorResponse(w, r, errors.New("file not found"), http.StatusNotFound, "File not found")
			return
		}

		ErrorResponse(w, r, err, http.StatusInternalServerError, "Unknown error while checking file")
		return
	}

	// Make sure it is a file, not directory
	if stat.IsDir() {
		ErrorResponse(w, r, errors.New("file is a directory"), http.StatusNotFound, "File is a directory")
		return
	}

	file, err := os.Open(path)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer file.Close()

	// Send the file contents
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": stat.Name()})
	w.Header().Set("Content-Disposition", disposition)
	http.ServeContent(w, r, "", stat.ModTime(), file)
}

// UploadFile uploads a file into the specified directory, or the shared directory if not specified
func UploadFile(w http.ResponseWriter, r *http.Request) {
	dir := r.FormValue("dir")
	if dir == "" {
		dir = config.Get().SharedFilesDir
		if dir == "" {
			ErrorResponse(w, r, errors.New("shared files directory not configured"), http.StatusNotImplemented, "Shared files directory not configured")
			return
		}
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Failed to read file")
		return
	}
	defer func(file multipart.File) {
		if err = file.Close(); err != nil {
			slog.Error(err.Error())
		}
	}(file)

	filename := strings.ReplaceAll(header.Filename, string(filepath.Separator), "")

	if filename == "" {
		ErrorResponse(w, r, errors.New("file is required"), http.StatusBadRequest, "File is required")
		return
	}

	// Open file handle on disk to write to
	filePath := filepath.Join(dir, filename)
	f, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE, 0o666)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer func(f *os.File) {
		if err = f.Close(); err != nil {
			slog.Error(err.Error())
		}
	}(f)

	_, err = io.Copy(f, file)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to write file")
		return
	}

	render.Status(r, http.StatusCreated)
}
