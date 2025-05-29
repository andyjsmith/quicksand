package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/andyjsmith/quicksand/agent/config"
	"github.com/andyjsmith/quicksand/agent/files"
	"github.com/andyjsmith/quicksand/agent/internal/pb"
)

type FilesServer struct {
	pb.UnimplementedQuicksandAgentFilesServer
}

// ListFiles returns a list of files in the given directory, defaulting to the shared directory
func (a FilesServer) ListFiles(ctx context.Context, request *pb.ListFilesRequest) (*pb.FileList, error) {
	path := request.GetPath()
	if path == "" {
		// List files in the shared directory by default
		if path = config.Get().SharedFilesDir; path == "" {
			return nil, errors.New("shared files directory not configured")
		}
	}

	filesList, err := files.ListFiles(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	return filesList, nil
}

func (a FilesServer) GetFile(ctx context.Context, request *pb.GetFileRequest) (*pb.FileContent, error) {
	path := ""

	switch request.WhichFile() {
	case pb.GetFileRequest_Path_case:
		path = request.GetPath()
	case pb.GetFileRequest_Name_case:
		path = filepath.Join(config.Get().SharedFilesDir, request.GetName())
	}

	if path == "" {
		return nil, errors.New("file not specified")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, errors.New("file does not exist")
	}

	b, err := os.ReadFile(filepath.Join(path, request.GetPath()))
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return pb.FileContent_builder{
		Content: b,
	}.Build(), nil
}
