package files

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
)

func TestListFiles(t *testing.T) {
	dir := t.TempDir()

	// Create test files
	for i := range 4 {
		path := filepath.Join(dir, strconv.Itoa(i))
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		for range i {
			_, err = f.Write([]byte{0x00})
			if err != nil {
				t.Fatal(err)
			}
		}
		f.Close()
	}

	// Create a directory
	err := os.Mkdir(filepath.Join(dir, "test"), 0o777)
	if err != nil {
		t.Fatal(err)
	}

	fileList, err := ListFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(fileList.Files) != 4 {
		t.Fatalf("Expected 4 items, got %d", len(fileList.Files))
	}

	// Check the properties of each file
	for i, item := range fileList.Files {
		if item.Name != strconv.Itoa(i) {
			t.Fatalf("Expected item name %q, got %q", strconv.Itoa(i), item.Name)
		}

		if item.Type != pb.File_FILE {
			t.Fatalf("Expected item type %q, got %q", pb.File_FILE, item.Type)
		}

		if item.Size != int64(i) {
			t.Fatalf("Expected item size %d, got %d", i, item.Size)
		}

		mod := time.Unix(item.Modified, 0)
		now := time.Now()

		if mod.After(now) {
			t.Fatalf("Modified time is in the future: %d", item.Modified)
		}

		if mod.Before(now.Add(-60 * time.Second)) {
			t.Fatalf("Modified time is too old: %d", item.Modified)
		}
	}
}
