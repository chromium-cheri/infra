// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/runner"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

type CrosGcsPublishContainer struct {
	Name                    string
	ContainerImage          string
	Volumes                 []string
	EnvVars                 []string
	Network                 string
	Expose                  []string
	StartCmd                []string
	ServiceAcctCredsFileDir string
	TestArtifactsDir        string
	TempDirLoc              string
	StartContainerReq       *api.StartContainerRequest
	StartContainerResp      *api.StartContainerResponse
}

const GceMetadataHost = "GCE_METADATA_HOST"
const GceMetadataIp = "GCE_METADATA_IP"
const GceMetadataRoot = "GCE_METADATA_ROOT"

const CrosGcsPublishLogsDir = "/tmp/gcs-publish/"
const CrosGcsPublishServiceAcctsCredsDir = "/tmp/gcs-publish-service-creds/"
const CrosGcsPublishTestArtifactsDir = "/tmp/gcs-publish-test-artifacts/"
const CrosGcsPublishPort = "43147"

func InitializeGcsPublish(ctx context.Context, gcsPublishContainer *CrosGcsPublishContainer) (*CrosGcsPublishContainer, error) {
	if gcsPublishContainer.ContainerImage == "" {
		return gcsPublishContainer, fmt.Errorf("No container image provided for gcs publish container")
	}

	if gcsPublishContainer.Name == "" {
		id := uuid.New().String()
		gcsPublishContainer.Name = fmt.Sprintf("gcs-publish-container-%s", strings.Split(id, "-")[0])
	}

	if len(gcsPublishContainer.Volumes) == 0 {
		tempDirLoc, err := common.CreateTempDir(ctx, "gcs-publish")
		if err != nil {
			return gcsPublishContainer, errors.Annotate(err, "Failed to create temp dir for gcs-publish").Err()
		}
		log.Printf("temp dir created for gcs-publish: %s", tempDirLoc)
		gcsPublishContainer.TempDirLoc = tempDirLoc
		gcsPublishContainer.Volumes = []string{
			fmt.Sprintf("%s:%s", tempDirLoc, CrosGcsPublishLogsDir),
			fmt.Sprintf("%s:%s", gcsPublishContainer.ServiceAcctCredsFileDir, CrosGcsPublishServiceAcctsCredsDir),
			fmt.Sprintf("%s:%s", gcsPublishContainer.TestArtifactsDir, CrosGcsPublishTestArtifactsDir),
		}
	}

	if gcsPublishContainer.Network == "" {
		gcsPublishContainer.Network = "host"
	}

	if len(gcsPublishContainer.StartCmd) == 0 {
		gcsPublishContainer.StartCmd = []string{"gcs-publish", "server", "-port", CrosGcsPublishPort}
	}

	// Get GCE Metadata Server Env var infos
	//envVars := []string{}
	if host, present := os.LookupEnv(GceMetadataHost); present == true {
		gcsPublishContainer.EnvVars = append(gcsPublishContainer.EnvVars, fmt.Sprintf("%s=%s", GceMetadataHost, host))
	}
	if ip, present := os.LookupEnv(GceMetadataIp); present == true {
		gcsPublishContainer.EnvVars = append(gcsPublishContainer.EnvVars, fmt.Sprintf("%s=%s", GceMetadataIp, ip))
	}
	if root, present := os.LookupEnv(GceMetadataRoot); present == true {
		gcsPublishContainer.EnvVars = append(gcsPublishContainer.EnvVars, fmt.Sprintf("%s=%s", GceMetadataRoot, root))
	}

	//gcsPublishContainer.StartCmd = append(startCmd, "gcs-publish", "server", "-port", CrosGcsPublishPort)

	if gcsPublishContainer.StartContainerReq == nil {
		additionalOptions := &api.StartContainerRequest_Options{
			Network: gcsPublishContainer.Network,
			Expose:  []string{},
			Volume:  gcsPublishContainer.Volumes,
			Env:     gcsPublishContainer.EnvVars,
		}
		gcsPublishContainer.StartContainerReq = &api.StartContainerRequest{Name: gcsPublishContainer.Name, ContainerImage: gcsPublishContainer.ContainerImage, StartCommand: gcsPublishContainer.StartCmd, AdditionalOptions: additionalOptions}
	}

	return gcsPublishContainer, nil
}

func StartGcsPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, gcsPublishContainer *CrosGcsPublishContainer) error {
	gcsPublishContainer, err := InitializeGcsPublish(ctx, gcsPublishContainer)
	if err != nil {
		return errors.Annotate(err, "error during gcs publish container initialization").Err()
	}

	// // Get GCE Metadata Server Env var infos
	// envVars := []string{}
	// if host, present := os.LookupEnv(GceMetadataHost); present == true {
	// 	envVars = append(envVars, "-e", fmt.Sprintf("%s=%s", GceMetadataHost, host))
	// }
	// if ip, present := os.LookupEnv(GceMetadataIp); present == true {
	// 	envVars = append(envVars, "-e", fmt.Sprintf("%s=%s", GceMetadataIp, ip))
	// }
	// if root, present := os.LookupEnv(GceMetadataRoot); present == true {
	// 	envVars = append(envVars, "-e", fmt.Sprintf("%s=%s", GceMetadataRoot, root))
	// }

	// gcsPublishContainer.StartContainerResp, err = ctr.StartContainerDocker(ctx, *gcsPublishContainer.StartContainerReq, envVars)
	gcsPublishContainer.StartContainerResp, err = ctr.StartContainer(ctx, *gcsPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during starting gcs-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing starting gcs-publish container").Err()
	}
	return nil
}

func StopGcsPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, gcsPublishContainer CrosGcsPublishContainer) error {
	err := ctr.StopContainer(ctx, *gcsPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during stopping gcs-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping gcs-publish container").Err()
	}
	return nil
}

func ConnectToGcsPublishService(ctx context.Context, serverAddress string) (api.GenericPublishServiceClient, error) {
	// Connect with gcs-publish service
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with gcs-publish server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with gcs-publish service")

	gcsPublishClient := api.NewGenericPublishServiceClient(conn)
	if gcsPublishClient == nil {
		log.Fatal("GenericPublishServiceClient is nil")
	}
	return gcsPublishClient, nil
}
