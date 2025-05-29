package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
)

func ref[T any](d T) *T {
	return &d
}

type ExecServer struct {
	pb.UnimplementedQuicksandAgentExecServer
}

const maxTimeout = 60_000 // in milliseconds
const waitDelay = 5 * time.Second

func (a ExecServer) RunCommand(ctx context.Context, request *pb.RunCommandRequest) (*pb.RunCommandResponse, error) {
	if request.GetProgram() == "" {
		return nil, errors.New("program is required")
	}

	// Limit timeout to maximum allowed, or default to it if 0 or not set
	if request.GetTimeout() == 0 || request.GetTimeout() > maxTimeout {
		request.SetTimeout(maxTimeout)
	}

	if request.GetNoWait() {
		// Fire and forget
		cmd := exec.Command(request.GetProgram(), request.GetArgs()...)
		err := cmd.Start()
		if err != nil {
			return nil, fmt.Errorf("failed to start program: %v", err)
		}
		err = cmd.Process.Release()
		if err != nil {
			return nil, fmt.Errorf("failed to release process: %v", err)
		}

		return &pb.RunCommandResponse{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(request.GetTimeout())*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, request.GetProgram(), request.GetArgs()...)
	cmd.WaitDelay = waitDelay
	cmd.Dir = request.GetCwd()

	if cmd.Stdout != nil || cmd.Stderr != nil {
		return nil, fmt.Errorf("stdout or stderr already set: %v", cmd.Stderr)
	}

	var joinedOutput bytes.Buffer
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if request.GetJoinOutput() {
		cmd.Stdout = &joinedOutput
		cmd.Stderr = &joinedOutput
	} else {
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start program: %v", err)
	}

	_ = cmd.Wait()

	return pb.RunCommandResponse_builder{
		ExitCode: ref(int32(cmd.ProcessState.ExitCode())),
		TimedOut: ref(ctx.Err() != nil), // slight race here if process completes just before timeout is reached
		Output:   joinedOutput.Bytes(),
		Stdout:   stdout.Bytes(),
		Stderr:   stderr.Bytes(),
	}.Build(), nil
}

func (a ExecServer) OpenShell(ctx context.Context, request *pb.OpenShellRequest) (*pb.OpenShellResponse, error) {
	return &pb.OpenShellResponse{}, nil
}
