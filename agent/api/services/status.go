package services

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
)

type StatusServer struct {
	pb.UnimplementedQuicksandAgentStatusServer
}

func (a StatusServer) GetHealth(ctx context.Context, request *pb.HealthRequest) (*pb.HealthReply, error) {
	return pb.HealthReply_builder{
		Status: pb.HealthReply_OK.Enum(),
	}.Build(), nil
}

func (a StatusServer) GetVersion(ctx context.Context, empty *pb.Empty) (*pb.Version, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil, fmt.Errorf("could not read build info")
	}

	return pb.Version_builder{
		Version: &info.Main.Version,
	}.Build(), nil
}
