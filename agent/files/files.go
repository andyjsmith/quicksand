package files

import (
	"os"
	"path/filepath"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
)

func ref[T any](d T) *T {
	return &d
}

func ListFiles(dir string) (*pb.FileList, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.FileMetadata, 0, len(items))
	for _, item := range items {
		itemInfo, err := item.Info()
		if err != nil {
			return nil, err
		}

		fileType := pb.FileMetadata_FILE
		if itemInfo.IsDir() {
			fileType = pb.FileMetadata_DIRECTORY
		}

		result = append(result, pb.FileMetadata_builder{
			Type:     &fileType,
			Path:     ref(itemInfo.Name()),
			Name:     ref(filepath.Join(dir, item.Name())),
			Size:     ref(itemInfo.Size()),
			Modified: ref(itemInfo.ModTime().Unix()),
		}.Build())
	}

	fl := &pb.FileList{}
	fl.SetFiles(result)
	return fl, nil
}
