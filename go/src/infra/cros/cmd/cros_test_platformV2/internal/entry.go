// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internal

import (
	"context"

	"infra/cros/cmd/cros_test_platformV2/containers"
	"infra/cros/cmd/cros_test_platformV2/tools/crostoolrunner"

	"infra/cros/cmd/cros_test_runner/common"

	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

func Execute() error {
	// Flow:
	// Get request
	// Parse request
	//     Determine the containers/order
	//     start CTrv2 in Server mode
	//     Fetch first container in order, run it. Stop container
	//     Fetch other containers (in order) in bg while first task runs.
	// for container in .... execute

	// For now, lets just start the CTRv2 binary, and launch a container.
	ctr, err := startCtr()
	if err != nil {
		fmt.Printf("Start CTR err %s,", err)
		return err
	}
	// authCtr(ctr)
	startContainer(ctr)

	return nil
}

func authCtr(ctr *crostoolrunner.CrosToolRunner) error {
	// gcloudAuthCommandExecution executes the gcloud registry auth command.
	ctr.GcloudAuth(context.Background(), "thedockerfilestring")
	return nil
}
func startCtr() (*crostoolrunner.CrosToolRunner, error) {
	fmt.Println("starting CTR")
	ctx := context.Background()
	ctrCipd := crostoolrunner.CtrCipdInfo{
		Version:        "latest",
		CtrCipdPackage: common.CtrCipdPackage,
	}

	ctr := &crostoolrunner.CrosToolRunner{CtrCipdInfo: ctrCipd}
	if err := ctr.Initialize(ctx); err != nil {
		return nil, errors.Annotate(err, "CTR initialization error: ").Err()
	}
	err := ctr.StartCTRServerAsync(ctx)
	if err != nil {

		fmt.Printf("start CTR err: %s", err)
	}
	addr, err := ctr.GetServerAddressFromServiceMetadata(ctx)
	if err != nil {
		fmt.Printf("err on startup %s", err)
	}
	// Connect to server
	_, err = ctr.ConnectToCTRServer(ctx, addr)
	if err != nil {
		return nil, errors.Annotate(err, "cros-tool-runner connect to server error: ").Err()
	}
	fmt.Println(addr)
	return ctr, nil

}

func startContainer(ctr *crostoolrunner.CrosToolRunner) error {
	ctx := context.Background()
	fmt.Println("Starting container")
	container := containers.NewNonTemplatedContainer("cros-test-finder", "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:drallion-cq.R114-15405.0.0-80071-8785172826928951169", ctr)
	container.StartCmd = []string{"cros-test-finder", "server", "-port", "0"}
	serverAddress, err := container.ProcessContainer(ctx, nil)
	if err != nil {
		return errors.Annotate(err, "error processing container: ").Err()
	}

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

	// Create new client.
	testClient := api.NewTestFinderServiceClient(conn)
	if testClient == nil {
		return fmt.Errorf("testFinderServiceClient is nil")
	}

	CrosTestFinderServiceClient := testClient
	fmt.Printf("client: %s", CrosTestFinderServiceClient)
	return nil
}
