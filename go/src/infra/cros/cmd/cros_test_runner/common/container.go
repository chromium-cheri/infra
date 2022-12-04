package common

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func StartContainer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient, startContainerReq api.StartContainerRequest) (*api.StartContainerResponse, error) {
	resp, err := ctrClient.StartContainer(ctx, &startContainerReq, grpc.EmptyCallOption{})
	if err != nil {
		return nil, errors.Annotate(err, "error during starting container").Err()
	}
	log.Printf("Successfully started container")
	log.Printf("Resp recieved: %s", resp.String())
	return resp, nil
}

func StopContainer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient, startContainerReq api.StartContainerRequest) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("Docker: Stop container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	// Start the server
	cmd := exec.CommandContext(ctx, "sudo", "docker", "stop", startContainerReq.Name)
	LogExecutionDetails(ctx, step, cmd.Args)
	_, _, err = RunCommand(ctx, cmd, "docker-stop-container", nil, false)
	if err != nil {
		return fmt.Errorf("error during stopping container %s: %s", startContainerReq.Name, err.Error())
	}
	return nil
}

func GetGrpcDialOpts(ctx context.Context) []grpc.DialOption {
	opts := []grpc.DialOption{
		grpc.WithBlock(),
		grpc.WithTimeout(3 * time.Minute),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	return opts
}

func ConnectWithService(ctx context.Context, serverAddress string) (*grpc.ClientConn, error) {
	conn, err := grpc.Dial(serverAddress, GetGrpcDialOpts(ctx)...)
	if err != nil {
		log.Printf("error during connecting to service: %s", err.Error())
		return nil, fmt.Errorf("error during connecting to service: %s", err.Error())
	}

	return conn, nil
}
