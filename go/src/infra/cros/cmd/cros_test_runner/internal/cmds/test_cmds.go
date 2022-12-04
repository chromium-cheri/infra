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

type CrosTestContainer struct {
	Name                       string
	ContainerImage             string
	DutContainer               CrosDutContainer
	CrosTestTemplate           *api.CrosTestTemplate
	StartTemplatedContainerReq *api.StartTemplatedContainerRequest
	StartContainerResp         *api.StartContainerResponse
	TempDirLoc                 string
}

const CrosTestResultDirName = "/tmp/testservice"

func InitializeCrosTest(ctx context.Context, crosTestContainer *CrosTestContainer) (*CrosTestContainer, error) {
	if crosTestContainer.ContainerImage == "" {
		return crosTestContainer, fmt.Errorf("No container image provided for cros-test container")
	}

	if crosTestContainer.Name == "" {
		id := uuid.New().String()
		crosTestContainer.Name = fmt.Sprintf("cros-test-container-%s", strings.Split(id, "-")[0])
	}

	if crosTestContainer.CrosTestTemplate == nil {
		crosTestContainer.CrosTestTemplate = &api.CrosTestTemplate{}
	}

	testTemplate := crosTestContainer.CrosTestTemplate

	if testTemplate.GetNetwork() == "" {
		testTemplate.Network = "host"
	}

	if testTemplate.GetArtifactDir() == "" {
		tempDirLoc, err := common.CreateTempDir(ctx, "cros-test")
		if err != nil {
			return crosTestContainer, errors.Annotate(err, "Failed to create temp dir for test").Err()
		}
		crosTestContainer.TempDirLoc = tempDirLoc
		logging.Infof(ctx, "temp dir created for test: %s", tempDirLoc)
		testTemplate.ArtifactDir = tempDirLoc
	}

	if crosTestContainer.StartTemplatedContainerReq == nil {
		crosTestContainer.StartTemplatedContainerReq = &api.StartTemplatedContainerRequest{Name: crosTestContainer.Name, ContainerImage: crosTestContainer.ContainerImage, Template: &api.Template{Container: &api.Template_CrosTest{CrosTest: testTemplate}}}
	}

	return crosTestContainer, nil
}

func StartTestContainer(ctx context.Context, ctr runner.CrosToolRunner, testContainer *CrosTestContainer) error {
	testContainer, err := InitializeCrosTest(ctx, testContainer)
	if err != nil {
		return errors.Annotate(err, "error during cros-test container initialization").Err()
	}

	testContainer.StartContainerResp, err = ctr.StartTemplatedContainer(ctx, *testContainer.StartTemplatedContainerReq)
	if err != nil {
		logging.Infof(ctx, "error during starting cros-test container: %s", err.Error())
		return errors.Annotate(err, "error duing starting cros-test container").Err()
	}
	logging.Infof(ctx, "cros-test container start resp:", testContainer.StartContainerResp)
	return nil
}

func StoptestContainer(ctx context.Context, ctr runner.CrosToolRunner, testContainer CrosTestContainer) error {
	err := ctr.StopTemplatedContainer(ctx, *testContainer.StartTemplatedContainerReq)
	if err != nil {
		logging.Infof(ctx, "error during stopping cros-test container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping cros-test container").Err()
	}
	return nil
}

func ConnectToTestServer(ctx context.Context, serverAddress string) (api.ExecutionServiceClient, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Connect to test server"))
	var err error
	defer func() { step.End(err) }()
	// connect
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with test server at %s: %s", serverAddress, err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Connected with test service")

	// ctrClient := api.NewCrosToolRunnerContainerServiceClient(conn)
	testClient := api.NewExecutionServiceClient(conn)
	if testClient == nil {
		log.Fatal("testServiceClient is nil")
	}

	//ctr.CtrClient = testClient

	return testClient, nil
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
