package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"github.com/andyjsmith/quicksand/agent/api/services"
	"github.com/andyjsmith/quicksand/agent/config"
	"github.com/andyjsmith/quicksand/agent/internal/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Command-line flags
	debug := flag.Bool("debug", false, "enable debug mode")
	port := flag.Uint("port", 6000, "server port")
	host := flag.String("host", "127.0.0.1", "server listen address")
	flag.Parse()

	err := config.Load("agent_config.bin")
	if err != nil {
		panic(err)
	}

	address := fmt.Sprintf("%s:%d", *host, *port)

	// Start listener
	fmt.Printf("Starting server on %s\n", address)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	var opts []grpc.ServerOption
	grpcServer := grpc.NewServer(opts...)

	// Enable reflection if in debug mode
	if debug != nil && *debug {
		fmt.Println("Debug mode enabled")
		reflection.Register(grpcServer)
	}

	// Register services
	pb.RegisterQuicksandAgentStatusServer(grpcServer, &services.StatusServer{})
	pb.RegisterQuicksandAgentSystemServer(grpcServer, &services.SystemServer{})
	pb.RegisterQuicksandAgentExecServer(grpcServer, &services.ExecServer{})
	pb.RegisterQuicksandAgentFilesServer(grpcServer, &services.FilesServer{})

	// Start
	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
