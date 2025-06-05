package api

import (
	"archive/zip"
	"errors"
	"io"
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

	filesList, err := files.List(path)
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
		// Directory
		// Send the zipped dir name
		disposition := mime.FormatMediaType("attachment", map[string]string{"filename": stat.Name() + ".zip"})
		w.Header().Set("Content-Disposition", disposition)
		w.Header().Set("Content-Type", "application/zip")
		w := zip.NewWriter(w)
		defer w.Close()

		walker := func(itemPath string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			file, err := os.Open(itemPath)
			if err != nil {
				return err
			}
			defer file.Close()

			// Need to make itemPath relative so the zip doesn't have the whole directory structure
			relativePath, err := filepath.Rel(path, itemPath)
			if err != nil {
				return err
			}

			f, err := w.Create(relativePath)
			if err != nil {
				return err
			}

			_, err = io.Copy(f, file)
			if err != nil {
				return err
			}

			return nil
		}
		err = filepath.Walk(path, walker)
		if err != nil {
			panic(err)
		}
	} else {
		// File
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

	// Parse Content-Type and get boundary
	contentType := r.Header.Get("Content-Type")
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Invalid Content-Type")
		return
	}

	boundary, ok := params["boundary"]
	if !ok {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Missing boundary in Content-Type")
		return
	}

	// Read the multipart data from the original request
	mr := multipart.NewReader(r.Body, boundary)

	// TODO TODO TODO:::::
	// THis doesnt work, it still buffers to disk!!!!!!
	// Find a way to do this straight from HTTP to our destination file
	// (does this mean it is actually buffering to disk on the server too? fix as well!!!)

	part, err := mr.NextPart()
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Missing multipart content")
		return
	}
	defer part.Close()

	filename := strings.ReplaceAll(part.FileName(), string(filepath.Separator), "")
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
	defer f.Close()

	_, err = io.Copy(f, part)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to write file")
		return
	}

	render.Status(r, http.StatusCreated)
}
