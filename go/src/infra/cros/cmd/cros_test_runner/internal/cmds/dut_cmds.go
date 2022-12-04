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

type CrosDutContainer struct {
	Name                       string
	ContainerImage             string
	CrosDutTemplate            *api.CrosDutTemplate
	StartTemplatedContainerReq *api.StartTemplatedContainerRequest
	StartContainerResp         *api.StartContainerResponse
	TempDirLoc                 string
}

const CrosDutResultDirName = "/tmp/cros-dut"

// const crosProvisionDirName = "/tmp/provisionservice"

func InitializeCrosDut(ctx context.Context, dutContainer *CrosDutContainer) (*CrosDutContainer, error) {
	if dutContainer.ContainerImage == "" {
		return dutContainer, fmt.Errorf("No container image provided for test finder container")
	}

	if dutContainer.Name == "" {
		id := uuid.New().String()
		dutContainer.Name = fmt.Sprintf("cros-dut-container-%s", strings.Split(id, "-")[0])
	}

	dutTemplate := dutContainer.CrosDutTemplate
	if dutTemplate.GetCacheServer() == nil {
		return dutContainer, fmt.Errorf("No cache server provided for dut container")
	}

	if dutTemplate.GetDutAddress() == nil {
		return dutContainer, fmt.Errorf("No dut address provided for dut container")
	}

	if dutTemplate.GetNetwork() == "" {
		dutTemplate.Network = "host"
	}

	if dutTemplate.GetArtifactDir() == "" {
		tempDirLoc, err := common.CreateTempDir(ctx, "cros-dut")
		if err != nil {
			return dutContainer, errors.Annotate(err, "Failed to create temp dir for dut").Err()
		}
		dutContainer.TempDirLoc = tempDirLoc
		log.Printf("temp dir created for dut: %s", tempDirLoc)
		dutTemplate.ArtifactDir = tempDirLoc
	}

	if dutContainer.StartTemplatedContainerReq == nil {
		dutContainer.StartTemplatedContainerReq = &api.StartTemplatedContainerRequest{Name: dutContainer.Name, ContainerImage: dutContainer.ContainerImage, Template: &api.Template{Container: &api.Template_CrosDut{CrosDut: dutTemplate}}}
	}

	return dutContainer, nil
}

func StartDutContainer(ctx context.Context, ctr runner.CrosToolRunner, dutContainer *CrosDutContainer) error {
	dutContainer, err := InitializeCrosDut(ctx, dutContainer)
	if err != nil {
		return errors.Annotate(err, "error during cros-dut container initialization").Err()
	}

	dutContainer.StartContainerResp, err = ctr.StartTemplatedContainer(ctx, *dutContainer.StartTemplatedContainerReq)
	if err != nil {
		log.Printf("error during starting cros-dut container: %s", err.Error())
		return errors.Annotate(err, "error duing starting cros-dut container").Err()
	}
	return nil
}

func StopCrosDutContainer(ctx context.Context, ctr runner.CrosToolRunner, dutContainer *CrosDutContainer) error {
	err := ctr.StopTemplatedContainer(ctx, *dutContainer.StartTemplatedContainerReq)
	if err != nil {
		log.Printf("error during stopping cros-dut container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping cros-dut container").Err()
	}
	return nil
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
