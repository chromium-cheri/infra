package platform

import "context"

type HostIdentifier struct {
	Id string
}

type IPlatform interface {
	// GetHostIdentifier get a machine identifier that should be unique and stable
	GetHostIdentifier(context.Context) (string, error)
}
