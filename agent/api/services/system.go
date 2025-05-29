package services

import (
	"context"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
	"github.com/andyjsmith/quicksand/agent/system"
)

type SystemServer struct {
	pb.UnimplementedQuicksandAgentSystemServer
}

func (s SystemServer) GetInfo(ctx context.Context, request *pb.SystemInfoRequest) (*pb.SystemInfo, error) {
	return system.Info(ctx)
}

func (s SystemServer) GetStats(ctx context.Context, request *pb.SystemStatsRequest) (*pb.SystemStats, error) {
	return system.Stats(ctx)
}

func (s SystemServer) ListProcesses(ctx context.Context, request *pb.ListProcessesRequest) (*pb.ProcessList, error) {
	return system.Processes(ctx)
}
