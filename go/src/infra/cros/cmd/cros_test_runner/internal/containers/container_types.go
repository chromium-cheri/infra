package containers

import "infra/cros/cmd/cros_test_runner/internal/interfaces"

// All supported container types.
const (
	CrosProvisionTemplatedContainerType  interfaces.ContainerType = "CrosProvisionTemplatedContainer"
	CrosDutTemplatedContainerType                                 = "CrosDutTemplatedContainer"
	CrosTestTemplatedContainerType                                = "CrosTestTemplatedContainer"
	CrosGcsPublishTemplatedContainerType                          = "CrosGcsPublishTemplatedContainer"
	CrosTkoPublishTemplatedContainerType                          = "CrosTkoPublishTemplatedContainer"
	CrosRdbPublishTemplatedContainerType                          = "CrosRdbPublishTemplatedContainer"
)
