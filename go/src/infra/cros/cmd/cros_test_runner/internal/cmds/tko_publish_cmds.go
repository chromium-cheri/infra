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
	"strings"

	"github.com/google/uuid"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

type CrosTkoPublishContainer struct {
	Name               string
	ContainerImage     string
	Volumes            []string
	Network            string
	Expose             []string
	StartCmd           []string
	TestResultsDir     string
	TempDirLoc         string
	StartContainerReq  *api.StartContainerRequest
	StartContainerResp *api.StartContainerResponse
}

const CrosTkoPublishLogsDir = "/tmp/tko-publish/"

// const CrostkoPublishServiceAcctsCredsDir = "/tmp/tko-publish-service-creds/"
const CrosTkoPublishTestArtifactsDir = "/tmp/tko-publish-test-artifacts/"
const CrosTkoPublishPort = "43148"

func InitializeTkoPublish(ctx context.Context, tkoPublishContainer *CrosTkoPublishContainer) (*CrosTkoPublishContainer, error) {
	if tkoPublishContainer.ContainerImage == "" {
		return tkoPublishContainer, fmt.Errorf("No container image provided for tko publish container")
	}

	if tkoPublishContainer.Name == "" {
		id := uuid.New().String()
		tkoPublishContainer.Name = fmt.Sprintf("tko-publish-container-%s", strings.Split(id, "-")[0])
	}

	if len(tkoPublishContainer.Volumes) == 0 {
		tempDirLoc, err := common.CreateTempDir(ctx, "tko-publish")
		if err != nil {
			return tkoPublishContainer, errors.Annotate(err, "Failed to create temp dir for tko-publish").Err()
		}
		log.Printf("temp dir created for tko-publish: %s", tempDirLoc)
		tkoPublishContainer.TempDirLoc = tempDirLoc
		tkoPublishContainer.Volumes = []string{
			fmt.Sprintf("%s:%s", tempDirLoc, CrosTkoPublishLogsDir),
			// fmt.Sprintf("%s:%s", tkoPublishContainer.ServiceAcctCredsFileDir, CrostkoPublishServiceAcctsCredsDir),
			fmt.Sprintf("%s:%s", tkoPublishContainer.TestResultsDir, CrosTkoPublishTestArtifactsDir),
		}
	}

	if tkoPublishContainer.Network == "" {
		tkoPublishContainer.Network = "host"
	}

	if len(tkoPublishContainer.StartCmd) == 0 {
		tkoPublishContainer.StartCmd = []string{"tko-publish", "server", "-port", CrosTkoPublishPort}
	}

	//tkoPublishContainer.StartCmd = append(startCmd, "tko-publish", "server", "-port", CrostkoPublishPort)

	if tkoPublishContainer.StartContainerReq == nil {
		additionalOptions := &api.StartContainerRequest_Options{
			Network: tkoPublishContainer.Network,
			Expose:  []string{},
			Volume:  tkoPublishContainer.Volumes,
		}
		tkoPublishContainer.StartContainerReq = &api.StartContainerRequest{Name: tkoPublishContainer.Name, ContainerImage: tkoPublishContainer.ContainerImage, StartCommand: tkoPublishContainer.StartCmd, AdditionalOptions: additionalOptions}
	}

	return tkoPublishContainer, nil
}

func StartTkoPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, tkoPublishContainer *CrosTkoPublishContainer) error {
	tkoPublishContainer, err := InitializeTkoPublish(ctx, tkoPublishContainer)
	if err != nil {
		return errors.Annotate(err, "error during tko publish container initialization").Err()
	}

	tkoPublishContainer.StartContainerResp, err = ctr.StartContainer(ctx, *tkoPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during starting tko-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing starting tko-publish container").Err()
	}
	return nil
}

func StopTkoPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, tkoPublishContainer CrosTkoPublishContainer) error {
	err := ctr.StopContainer(ctx, *tkoPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during stopping tko-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping tko-publish container").Err()
	}
	return nil
}

func ConnectToTkoPublishService(ctx context.Context, serverAddress string) (api.GenericPublishServiceClient, error) {
	// Connect with tko-publish service
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with tko-publish server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with tko-publish service")

	tkoPublishClient := api.NewGenericPublishServiceClient(conn)
	if tkoPublishClient == nil {
		log.Fatal("GenericPublishServiceClient is nil")
	}
	return tkoPublishClient, nil
}
