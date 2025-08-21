package registry

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/andyjsmith/quicksand/internal/app"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"golang.org/x/mod/semver"
)

func extractZip(filename string) (string, error) {
	r, err := zip.OpenReader(filename)
	if err != nil {
		return "", err
	}
	defer r.Close()

	tempDir, err := os.MkdirTemp("", "qsand-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempDir)

	extractFile := func(f *zip.File) error {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		path := filepath.Join(tempDir, f.Name)
		if !strings.HasPrefix(path, filepath.Clean(tempDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", path)
		}

		if f.FileInfo().IsDir() {
			err = os.MkdirAll(path, f.Mode())
			if err != nil {
				return err
			}
		} else {
			err = os.MkdirAll(filepath.Dir(path), f.Mode())
			if err != nil {
				return err
			}
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(f, rc)
			if err != nil {
				return err
			}
		}
		return nil
	}

	for _, f := range r.File {
		err = extractFile(f)
		if err != nil {
			return "", err
		}
	}

	return tempDir, nil
}

type TemplateSpec struct {
	Version int `json:"$version"`

	Meta struct {
		Id          string `json:"id"`
		Version     string `json:"version"`
		Name        string `json:"name"`
		Subtitle    string `json:"subtitle"`
		Description string `json:"description"`
		Url         string `json:"url"`
		Author      struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Url   string `json:"url"`
		} `json:"author"`
	} `json:"meta"`

	Build struct {
		TemplatedFiles []string `json:"templatedFiles"`
	} `json:"build"`
}

func ImportTemplate(ctx context.Context, filename string, server *app.Server) error {
	vars := map[string]string{
		"locale":   "en_US.UTF-8",
		"language": "en",
		"keymap":   "us",
		"country":  "US",
		"hostname": "foo",
		"domain":   "quicksand.corp",
		"username": "user",
		"password": "password",
	}

	// Unzip the .qsand zip to a temporary directory
	tempDir, err := extractZip(filename)
	if err != nil {
		return err
	}

	// Load spec file
	specPath := filepath.Join(tempDir, "spec.json")
	if s, err := os.Stat(specPath); err != nil || s.IsDir() {
		return fmt.Errorf("spec.json not found in archive")
	}

	specBytes, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}

	// Unmarshall to JSON
	spec := &TemplateSpec{}
	err = json.Unmarshal(specBytes, spec)
	if err != nil {
		return err
	}

	// Check version
	if spec.Version != 1 {
		return fmt.Errorf("unsupported specfile version: %d", spec.Version)
	}

	// Check fields
	templateVersion := semver.Canonical(spec.Meta.Version)
	if templateVersion == "" {
		return fmt.Errorf("specfile missing or invalid version field")
	}
	if spec.Meta.Id == "" {
		return fmt.Errorf("specfile missing id field")
	}
	if spec.Meta.Name == "" {
		return fmt.Errorf("specfile missing name field")
	}

	// Fill in file templates
	for _, t := range spec.Build.TemplatedFiles {
		path := filepath.Join(tempDir, t)
		if !strings.HasPrefix(path, filepath.Clean(tempDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", path)
		}
		if s, err := os.Stat(path); err != nil || s.IsDir() {
			return fmt.Errorf("error accessing file: %s", path)
		}

		err = fillTemplate(path, vars)
		if err != nil {
			return fmt.Errorf("failed to fill template in file %s: %v", path, err)
		}
	}

	// TODO: add template to database in an in-progress state
	template, err := server.DB.CreateTemplate(ctx, db.CreateTemplateParams{
		Enabled:     false,
		Name:        spec.Meta.Name,
		Subtitle:    spec.Meta.Subtitle,
		Description: spec.Meta.Description,
		// TODO: author name, email, url
		// TODO: url
		Icon:     "",
		Iface:    "",
		Username: vars["username"],
		Password: vars["password"],
	})
	if err != nil {
		return fmt.Errorf("failed to create template: %v", err)
	}

	// Write out variables file
	varsFile, err := os.CreateTemp("", "qsand-*.json")
	if err != nil {
		return fmt.Errorf("failed to create variables file: %v", err)
	}
	defer func() {
		_ = varsFile.Close()
		_ = os.Remove(varsFile.Name())
	}()

	// Run packer with variables
	cmd := exec.Command("packer", "build", filename, "-var-file", varsFile.Name())
	cmd.Dir = tempDir

	// Copy stdout/stderr to file
	stdoutFile, err := os.CreateTemp("", "qsand-*.log")
	if err != nil {
		return fmt.Errorf("failed to create log file: %v", err)
	}
	defer func() {
		_ = stdoutFile.Close()
		_ = os.Remove(stdoutFile.Name())
	}()
	cmd.Stdout = stdoutFile
	cmd.Stderr = stdoutFile

	// Run the command
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("packer build failed: %v", err)
	}

	// TODO: Update the template in the database as available
	_, err = server.DB.UpdateTemplate(ctx, db.UpdateTemplateParams{
		ID:          template.ID,
		Vmid:        0, // TODO: need to get the VMID
		Name:        template.Name,
		Subtitle:    template.Subtitle,
		Description: template.Description,
		Software:    template.Software,
		Icon:        template.Icon,
		Iface:       template.Iface, // TODO: get iface
		Username:    template.Username,
		Password:    template.Password,
		Enabled:     true,
	})
	if err != nil {
		return fmt.Errorf("failed to update template: %v", err)
	}

	return nil
}

// Fill in the variables for a given template file
func fillTemplate(filename string, defaultVars map[string]string) error {
	vars := maps.Clone(defaultVars)

	// add custom variables to map (do before adding the above vars so that the above can't be overridden)

	fmt.Println("Generating template")
	tmpl, err := template.ParseFiles(filename)
	if err != nil {
		return err
	}
	tmpl.Option("missingkey=error")

	dstFp, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer dstFp.Close()

	fmt.Println("Executing template")
	err = tmpl.Execute(dstFp, vars)
	if err != nil {
		return err
	}

	return nil
}
