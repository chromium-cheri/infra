package containers

import "infra/cros/cmd/cros_test_runner/internal/interfaces"

// All supported container types.
const (
	// For testing purposes only
	UnsupportedContainerType            interfaces.ContainerType = "UnsupportedContainer"
	CrosProvisionTemplatedContainerType interfaces.ContainerType = "CrosProvisionTemplatedContainer"
)
