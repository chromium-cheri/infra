package common

import (
	"fmt"

	buildapi "go.chromium.org/chromiumos/config/go/build/api"
)

// Create container with provided name and digest, setting repository
// to the hostname `us-docker.pkg.dev` and project `cros-registry/test-services`.
func CreateTestServicesContainer(name, digest string) *buildapi.ContainerImageInfo {
	return &buildapi.ContainerImageInfo{
		Repository: &buildapi.GcrRepository{
			Hostname: "us-docker.pkg.dev",
			Project:  "cros-registry/test-services",
		},
		Name:   name,
		Digest: fmt.Sprintf("sha256:%s", digest),
		Tags:   []string{"prod"},
	}
}

func AddTestServiceContainerToImages(images map[string]*buildapi.ContainerImageInfo, name, digest string) {
	images[name] = CreateTestServicesContainer(name, digest)
}
