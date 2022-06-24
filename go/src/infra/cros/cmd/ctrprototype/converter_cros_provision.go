package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	pb "go.chromium.org/chromiumos/config/go/test/api"
	"infra/cros/cmd/ctrprototype/json"
)

func convertCrosProvisionRequest(req *pb.StartTemplatedContainerRequest, s *server, ctx context.Context) (*pb.StartContainerRequest, error) {
	provisionReq := req.GetCrosProvisionTemplate().GetInputFilePayload()
	crosDutContainer, _ := s.GetContainer(ctx, &pb.GetContainerRequest{Name: parseContainerName(provisionReq.DutServer.Address)})
	localPort, _ := strconv.ParseInt(getValuesOfMap(crosDutContainer.Container.PortMapping)[0], 10, 32)
	provisionReq.DutServer.Address = "localhost"
	provisionReq.DutServer.Port = int32(localPort)
	filename := fmt.Sprintf("/tmp/provision_request_%d.json", time.Now().UnixNano())
	json.MarshallToFile(filename, provisionReq)

	return &pb.StartContainerRequest{Name: req.Name, ContainerImage: req.ContainerImage,
		AdditionalOptions: []string{"--expose", "80", "-v", "/tmp:/tmp"}, //default port is 80
		StartCommand:      []string{"cros-provision", "server", "-input", filename}}, nil
}
