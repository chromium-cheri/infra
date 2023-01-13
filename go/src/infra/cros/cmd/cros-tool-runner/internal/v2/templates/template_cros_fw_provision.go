package templates

import (
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"infra/cros/cmd/cros-tool-runner/internal/v2/commands"
)

type crosFirmwareProvisionProcessor struct {
	placeholderPopulator placeholderPopulator
	cmdExecutor          cmdExecutor
}

func newCrosFirmwareProvisionProcessor() *crosFirmwareProvisionProcessor {
	return &crosFirmwareProvisionProcessor{
		placeholderPopulator:  newPopulatorRouter(),
		cmdExecutor:           &commands.ContextualExecutor{},
		defaultServerPort:     "8080",
		dockerArtifactDirName: "/tmp/cros-fw-provision",
	}
}

func (p *crosFirwmareProvisionProcessor) Process(request *api.StartTemplatedContainerRequest) (*api.StartContainerRequest, error) {
	t := request.GetTemplate().GetCrosFirmwareProvision()
	if t == nil {
		return nil, status.Error(codes.Internal, "unable to process")
	}

	volume := fmt.Sprintf("%s", p.dockerArtifactDirName)
	port := portZero
	expose := make([]string, 0)
	if request.Network != hostNetworkName {
		port = p.defaultServerPort
		expose = append(expose, port)
	}
	additionalOptions := &api.StartContainerRequest_Options{
		Network: request.Network,
		Expose:  expose,
		Volume:  []string{volume},
	}
	startCommand := []string{
		"cros-fw-provision",
		"server",
		"-port", port,
		"-log-path", p.dockerArtifactDirName,
	}
	p.processPlaceholders(request)
	return &api.StartContainerRequest{Name: request.Name, ContainerImage: request.ContainerImage, AdditionalOptions: additionalOptions, StartCommand: startCommand}, nil
}
