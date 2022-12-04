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
	"google.golang.org/grpc"
)

type Container struct {
	Name               string
	ContainerImage     string
	Volumes            []string
	Network            string
	Expose             []string
	StartCmd           []string
	StartContainerReq  *api.StartContainerRequest
	StartContainerResp *api.StartContainerResponse
}

func InitializeTF(ctx context.Context, testFinderContainer Container) (Container, error) {
	if testFinderContainer.ContainerImage == "" {
		return testFinderContainer, fmt.Errorf("No container image provided for test finder container")
	}

	if testFinderContainer.Name == "" {
		id := uuid.New().String()
		testFinderContainer.Name = fmt.Sprintf("test-finder-container-%s", strings.Split(id, "-")[0])
	}

	if len(testFinderContainer.Volumes) == 0 {
		tempDirLoc, err := common.CreateTempDir(ctx, "test-finder")
		if err != nil {
			return testFinderContainer, errors.Annotate(err, "Failed to create temp dir for test-finder").Err()
		}
		log.Printf("temp dir created for test-finder: %s", tempDirLoc)
		testFinderContainer.Volumes = []string{
			fmt.Sprintf("%s:%s", tempDirLoc, "/tmp/test/cros-test-finder"),
		}
	}

	if testFinderContainer.Network == "" {
		testFinderContainer.Network = "host"
	}

	if len(testFinderContainer.StartCmd) == 0 {
		testFinderContainer.StartCmd = []string{"cros-test-finder", "server"}
	}

	if testFinderContainer.StartContainerReq == nil {
		additionalOptions := &api.StartContainerRequest_Options{
			Network: testFinderContainer.Network,
			Expose:  []string{},
			Volume:  testFinderContainer.Volumes,
		}
		testFinderContainer.StartContainerReq = &api.StartContainerRequest{Name: testFinderContainer.Name, ContainerImage: testFinderContainer.ContainerImage, StartCommand: testFinderContainer.StartCmd, AdditionalOptions: additionalOptions}
	}

	return testFinderContainer, nil
}

func StartTestFinderContainer(ctx context.Context, ctr runner.CrosToolRunner, testFinderContainer Container) error {
	testFinderContainer, err := InitializeTF(ctx, testFinderContainer)
	if err != nil {
		return errors.Annotate(err, "error during test finder container initialization").Err()
	}

	testFinderContainer.StartContainerResp, err = ctr.StartContainer(ctx, *testFinderContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during starting test-finder container: %s", err.Error())
		return errors.Annotate(err, "error duing starting test-finder container").Err()
	}
	return nil
}

func StopTestFinderContainer(ctx context.Context, ctr runner.CrosToolRunner, testFinderContainer Container) error {
	err := ctr.StopContainer(ctx, *testFinderContainer.StartContainerReq)
	if err != nil {
		log.Printf("error during stopping test-finder container: %s", err.Error())
		return errors.Annotate(err, "error duing stopping test-finder container").Err()
	}
	return nil
}

func FindTests(ctx context.Context, ctfClient api.TestFinderServiceClient, testFinderReq *api.CrosTestFinderRequest) error {
	// inputFilePath, err := CreateTestFinderInputFile(ctx)
	// if err != nil {
	// 	return errors.Annotate(err, "error during creating test-finder request").Err()
	// }

	if testFinderReq == nil {
		testFinderReq = &api.CrosTestFinderRequest{
			TestSuites: []*api.TestSuite{
				{
					Name: "bvt-tast-cq",
					Spec: &api.TestSuite_TestCaseTagCriteria_{
						TestCaseTagCriteria: &api.TestSuite_TestCaseTagCriteria{
							Tags:        []string{"group:mainline"},
							TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
						},
					},
				},
			},
		}
	}

	resp, err := ctfClient.FindTests(ctx, testFinderReq, grpc.EmptyCallOption{})
	if err != nil {
		return err
	}
	log.Printf("ctf resp: %s", resp)
	return nil
}

func ConnectToTestFinderService(ctx context.Context, serverAddress string) (api.TestFinderServiceClient, error) {
	// Connect with Test-finder service
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with TF server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with TF service")

	ctfClient := api.NewTestFinderServiceClient(conn)
	if ctfClient == nil {
		log.Fatal("TestFinderServiceClient is nil")
	}
	return ctfClient, nil

}
