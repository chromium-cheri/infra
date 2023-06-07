// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_platformV2/containers"
	managers "infra/cros/cmd/cros_test_platformV2/docker_managers"
	"infra/cros/cmd/cros_test_runner/common"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
)

type FilterExecutor struct {
	Ctr  managers.ContainerManager
	resp *api.TestSuite

	conn *grpc.ClientConn
}

func (ex *FilterExecutor) Execute(ctx context.Context, cmd string) error {
	if cmd == "run" {
		return nil // Call the (running) binary inside the executing container.
	} else if cmd == "init" {
		// TODO, consider moving this to "process", and adjusting process to meet our needs.
		ex.init("test", "one")
		return nil // containers.StartContainer(ex.Ctr, "cros-test-finder", "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:drallion-cq.R114-15405.0.0-80071-8785172826928951169")
	} else if cmd == "stop" {
		return nil // Stop containers.
	}
	return fmt.Errorf("invalid command given: %s\n", cmd)
}
func (ex *FilterExecutor) run() error {
	// Call binary, put the resp in ex.resp = ...
	return nil
}

// init starts the container, creates a client.
func (ex *FilterExecutor) init(binary_name string, container_path string) error {
	ctx := context.Background()
	fmt.Println("Starting container")
	// "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:drallion-cq.R114-15405.0.0-80071-8785172826928951169"
	container := containers.NewNonTemplatedContainer(binary_name, container_path, ex.Ctr)
	container.StartCmd = []string{binary_name, "server", "-port", "0"}

	// Process does the init, run, getServer.
	serverAddress, err := container.ProcessContainer(ctx, nil)
	if err != nil {
		return errors.Annotate(err, "error processing container: ").Err()
	}
	fmt.Println("Started container")

	// Connect with the service.
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		fmt.Printf(
			"error during connecting with cros-test-finder server at %s: %s",
			serverAddress,
			err.Error())
		return err
	}
	fmt.Printf("Connected with cros-test-finder service.")

	ex.conn = conn

	// Current question: How do we know how to make a connection to the client?
	// Abstract client interface? Has to be...
	// Below is an example of making a conn to TestFinder...
	// testClient := api.NewTestFinderServiceClient(conn)
	// if testClient == nil {
	// 	return fmt.Errorf("testFinderServiceClient is nil")
	// }

	return nil
}
