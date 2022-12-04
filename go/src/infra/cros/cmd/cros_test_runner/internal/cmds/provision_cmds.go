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
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

type CrosProvisionContainer struct {
	Name                       string
	ContainerImage             string
	DutContainer               CrosDutContainer
	CrosProvisionTemplate      *api.CrosProvisionTemplate
	StartTemplatedContainerReq *api.StartTemplatedContainerRequest
	StartContainerResp         *api.StartContainerResponse
	TempDirLoc                 string
}

const CrosProvisionResultDirName = "/tmp/provisionservice"

func InitializeCrosProvision(ctx context.Context, crosProvisionContainer *CrosProvisionContainer) (*CrosProvisionContainer, error) {
	if crosProvisionContainer.ContainerImage == "" {
		return crosProvisionContainer, fmt.Errorf("No container image provided for test finder container")
	}

	if crosProvisionContainer.Name == "" {
		id := uuid.New().String()
		crosProvisionContainer.Name = fmt.Sprintf("cros-provision-container-%s", strings.Split(id, "-")[0])
	}

	provisionTemplate := crosProvisionContainer.CrosProvisionTemplate

	if provisionTemplate.GetNetwork() == "" {
		provisionTemplate.Network = "host"
	}

	if provisionTemplate.GetArtifactDir() == "" {
		tempDirLoc, err := common.CreateTempDir(ctx, "cros-provision")
		if err != nil {
			return crosProvisionContainer, errors.Annotate(err, "Failed to create temp dir for provision").Err()
		}
		crosProvisionContainer.TempDirLoc = tempDirLoc
		log.Printf("temp dir created for provision: %s", tempDirLoc)
		provisionTemplate.ArtifactDir = tempDirLoc
	}

	if provisionTemplate.GetInputRequest() == nil {
		return crosProvisionContainer, fmt.Errorf("No input request provided for provision container")
	}

	if crosProvisionContainer.StartTemplatedContainerReq == nil {
		crosProvisionContainer.StartTemplatedContainerReq = &api.StartTemplatedContainerRequest{Name: crosProvisionContainer.Name, ContainerImage: crosProvisionContainer.ContainerImage, Template: &api.Template{Container: &api.Template_CrosProvision{CrosProvision: provisionTemplate}}}
	}

	return crosProvisionContainer, nil
}

func StartProvisionContainer(ctx context.Context, ctr runner.CrosToolRunner, provisionContainer *CrosProvisionContainer) error {
	provisionContainer, err := InitializeCrosProvision(ctx, provisionContainer)
	if err != nil {
		return errors.Annotate(err, "error during cros-provision container initialization").Err()
	}

	provisionContainer.StartContainerResp, err = ctr.StartTemplatedContainer(ctx, *provisionContainer.StartTemplatedContainerReq)
	if err != nil {
		log.Printf("error during starting cros-provision container: %s", err.Error())
		return errors.Annotate(err, "error duing starting cros-dut container").Err()
	}
	log.Printf("cros-provision container start resp:", provisionContainer.StartContainerResp)
	return nil
}

func StopProvisionContainer(ctx context.Context, ctr runner.CrosToolRunner, provisionContainer CrosProvisionContainer) error {
	err := ctr.StopTemplatedContainer(ctx, *provisionContainer.StartTemplatedContainerReq)
	if err != nil {
		log.Printf("error during stopping cros-provision container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping cros-provision container").Err()
	}
	return nil
}

func ConnectToProvsionServer(ctx context.Context, serverAddress string) (api.GenericProvisionServiceClient, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Connect to provision server"))
	var err error
	defer func() { step.End(err) }()
	// connect
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with provision server at %s: %s", serverAddress, err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Connected with provision service")

	// ctrClient := api.NewCrosToolRunnerContainerServiceClient(conn)
	provisionClient := api.NewGenericProvisionServiceClient(conn)
	if provisionClient == nil {
		log.Fatal("ProvisionServiceClient is nil")
	}

	//ctr.CtrClient = provisionClient

	return provisionClient, nil
}

// func FindTests(ctx context.Context, ctfClient api.TestFinderServiceClient, testFinderReq *api.CrosTestFinderRequest) error {
// 	// inputFilePath, err := CreateTestFinderInputFile(ctx)
// 	// if err != nil {
// 	// 	return errors.Annotate(err, "error during creating test-finder request").Err()
// 	// }

// 	if testFinderReq == nil {
// 		testFinderReq = &api.CrosTestFinderRequest{
// 			TestSuites: []*api.TestSuite{
// 				{
// 					Name: "bvt-tast-cq",
// 					Spec: &api.TestSuite_TestCaseTagCriteria_{
// 						TestCaseTagCriteria: &api.TestSuite_TestCaseTagCriteria{
// 							Tags:        []string{"group:mainline"},
// 							TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
// 						},
// 					},
// 				},
// 			},
// 		}
// 	}

// 	resp, err := ctfClient.FindTests(ctx, testFinderReq, grpc.EmptyCallOption{})
// 	if err != nil {
// 		return err
// 	}
// 	log.Printf("ctf resp: %s", resp)
// 	return nil
// }

// func ConnectToTestFinderService(ctx context.Context, serverAddress string) (api.TestFinderServiceClient, error) {
// 	// Connect with Test-finder service
// 	conn, err := common.ConnectWithService(ctx, serverAddress)
// 	if err != nil {
// 		log.Printf("error during connecting with TF server: %s", err.Error())
// 		return nil, err
// 	}
// 	log.Printf("Connected with TF service")

// 	ctfClient := api.NewTestFinderServiceClient(conn)
// 	if ctfClient == nil {
// 		log.Fatal("TestFinderServiceClient is nil")
// 	}
// 	return ctfClient, nil

// }
