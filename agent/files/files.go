package files

import (
	"os"
)

type FileType int

const (
	FileTypeUnknown   FileType = 0
	FileTypeFile      FileType = 1
	FileTypeDirectory FileType = 2
)

type Item struct {
	Name     string   `json:"name"`
	Size     int64    `json:"size"`
	Modified int64    `json:"modified"`
	Type     FileType `json:"type"`
}

func List(dir string) ([]Item, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	result := make([]Item, 0, len(items))
	for _, item := range items {
		itemInfo, err := item.Info()
		if err != nil {
			return nil, err
		}

		fileType := FileTypeFile
		if itemInfo.IsDir() {
			fileType = FileTypeDirectory
		}

		result = append(result, Item{
			Name:     item.Name(),
			Size:     itemInfo.Size(),
			Modified: itemInfo.ModTime().Unix(),
			Type:     fileType,
		})
	}

	return result, nil
}

func ListFiles(dir string) ([]Item, error) {
	files, err := List(dir)
	if err != nil {
		return nil, err
	}

	result := make([]Item, 0, len(files))
	for _, file := range files {
		if file.Type == FileTypeFile {
			result = append(result, file)
		}
	}

	return result, nil
}
