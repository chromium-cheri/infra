package interfaces

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// Container type
type ContainerType string

// ContainerInterface defines the contract a container will have to satisfy.
type ContainerInterface interface {
	Initialize(context.Context, *api.Template) error
	StartContainer(context.Context) (*api.StartContainerResponse, error)
	GetContainer(context.Context) (*api.GetContainerResponse, error)
	StopContainer(context.Context) error
	GetContainerType() ContainerType
	GetLogsLocation() (string, error)
	ProcessContainer(context.Context, *api.Template) (string, error)
}

// AbstractContainer satisfies the container requirement that is common to all.
type AbstractContainer struct {
	ContainerInterface
}
