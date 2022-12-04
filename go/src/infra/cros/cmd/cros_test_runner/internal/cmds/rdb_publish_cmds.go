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
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

type CrosRdbPublishContainer struct {
	Name               string
	ContainerImage     string
	Volumes            []string
	EnvVars            []string
	Network            string
	Expose             []string
	StartCmd           []string
	TestResultsDir     string
	TempDirLoc         string
	StartContainerReq  *api.StartContainerRequest
	StartContainerResp *api.StartContainerResponse
}

const CrosRdbPublishLogsDir = "/tmp/rdb-publish/"

// const CrosrdbPublishServiceAcctsCredsDir = "/tmp/rdb-publish-service-creds/"
const CrosRdbPublishTestArtifactsDir = "/tmp/rdb-publish-test-artifacts/"
const CrosRdbLuciContextDir = "/tmp/rdb-luci-context/"
const CrosRdbPublishPort = "43149"

const LuciContext = "LUCI_CONTEXT"

func InitializeRdbPublish(ctx context.Context, rdbPublishContainer *CrosRdbPublishContainer) (*CrosRdbPublishContainer, error) {
	if rdbPublishContainer.ContainerImage == "" {
		return rdbPublishContainer, fmt.Errorf("No container image provided for rdb publish container")
	}

	if rdbPublishContainer.Name == "" {
		id := uuid.New().String()
		rdbPublishContainer.Name = fmt.Sprintf("rdb-publish-container-%s", strings.Split(id, "-")[0])
	}

	if len(rdbPublishContainer.Volumes) == 0 {
		tempDirLoc, err := common.CreateTempDir(ctx, "rdb-publish")
		if err != nil {
			return rdbPublishContainer, errors.Annotate(err, "Failed to create temp dir for rdb-publish").Err()
		}
		log.Printf("temp dir created for rdb-publish: %s", tempDirLoc)
		rdbPublishContainer.TempDirLoc = tempDirLoc
		rdbPublishContainer.Volumes = []string{
			fmt.Sprintf("%s:%s", tempDirLoc, CrosRdbPublishLogsDir),
			//fmt.Sprintf("%s:%s", luciContextParentDir, CrosRdbLuciContextDir),
			// fmt.Sprintf("%s:%s", rdbPublishContainer.TestResultsDir, CrosRdbPublishTestArtifactsDir),
		}
	}

	if luciContextLoc, present := os.LookupEnv(LuciContext); present == true {
		luciContextParentDir := filepath.Dir(luciContextLoc)
		luciContextBase := filepath.Base(luciContextLoc)
		rdbPublishContainer.EnvVars = append(rdbPublishContainer.EnvVars, fmt.Sprintf("%s=%s", LuciContext, filepath.Join(CrosRdbLuciContextDir, luciContextBase)))
		rdbPublishContainer.Volumes = append(rdbPublishContainer.Volumes, fmt.Sprintf("%s:%s", luciContextParentDir, CrosRdbLuciContextDir))
	}

	if rdbPublishContainer.Network == "" {
		rdbPublishContainer.Network = "host"
	}

	if len(rdbPublishContainer.StartCmd) == 0 {
		rdbPublishContainer.StartCmd = []string{"rdb-publish", "server", "-port", CrosRdbPublishPort}
	}

	//rdbPublishContainer.StartCmd = append(startCmd, "rdb-publish", "server", "-port", CrosrdbPublishPort)

	if rdbPublishContainer.StartContainerReq == nil {
		additionalOptions := &api.StartContainerRequest_Options{
			Network: rdbPublishContainer.Network,
			Expose:  []string{},
			Volume:  rdbPublishContainer.Volumes,
			Env:     rdbPublishContainer.EnvVars,
		}
		rdbPublishContainer.StartContainerReq = &api.StartContainerRequest{Name: rdbPublishContainer.Name, ContainerImage: rdbPublishContainer.ContainerImage, StartCommand: rdbPublishContainer.StartCmd, AdditionalOptions: additionalOptions}
	}

	return rdbPublishContainer, nil
}

func StartRdbPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, rdbPublishContainer *CrosRdbPublishContainer) error {
	rdbPublishContainer, err := InitializeRdbPublish(ctx, rdbPublishContainer)
	if err != nil {
		return errors.Annotate(err, "error during rdb publish container initialization").Err()
	}

	rdbPublishContainer.StartContainerResp, err = ctr.StartContainer(ctx, *rdbPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during starting rdb-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing starting rdb-publish container").Err()
	}
	return nil
}

func StopRdbPublishContainer(ctx context.Context, ctr runner.CrosToolRunner, rdbPublishContainer CrosRdbPublishContainer) error {
	err := ctr.StopContainer(ctx, *rdbPublishContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during stopping rdb-publish container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping rdb-publish container").Err()
	}
	return nil
}

func ConnectToRdbPublishService(ctx context.Context, serverAddress string) (api.GenericPublishServiceClient, error) {
	// Connect with rdb-publish service
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with rdb-publish server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with rdb-publish service")

	rdbPublishClient := api.NewGenericPublishServiceClient(conn)
	if rdbPublishClient == nil {
		log.Fatal("GenericPublishServiceClient is nil")
	}
	return rdbPublishClient, nil
}
