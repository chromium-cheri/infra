// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execute

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"sync"

	"infra/cros/cmd/cros_test_runner/internal/cmdorchestrator"
	"infra/cros/cmd/cros_test_runner/internal/runner"

	"github.com/gogo/protobuf/jsonpb"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner/steps"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	dummyTestID = "original test"
)

func logInputs(ctx context.Context, input *skylab_test_runner.CFTTestRequest) (err error) {
	step, ctx := build.StartStep(ctx, "inputs")
	defer func() { step.End(err) }()
	step.SetSummaryMarkdown(fmt.Sprintf("* [parent CTP](https://cr-buildbucket.appspot.com/build/%d)", input.GetParentBuildId()))
	req := step.Log("input proto")
	marsh := jsonpb.Marshaler{Indent: "  "}
	if err = marsh.Marshal(req, input); err != nil {
		return errors.Annotate(err, "failed to marshal proto").Err()
	}
	return nil
}

func marshalInput(ctx context.Context, input *steps.RunTestsRequest) (tests map[string]*skylab_test_runner.Request_Test, err error) {
	step, ctx := build.StartStep(ctx, "marshal input")
	defer func() { step.End(err) }()
	tests = make(map[string]*skylab_test_runner.Request_Test)
	for k, v := range input.GetRequest().GetTests() {
		if k == dummyTestID {
			return tests, errors.Reason("cannot use reserved key %s as test key in input", dummyTestID).Err()
		}
		tests[k] = v
	}
	if input.GetRequest().GetTest() != nil {
		tests[dummyTestID] = input.GetRequest().GetTest()
	}
	return tests, nil
}

func parseEnvironment(ctx context.Context) (hostName string, err error) {
	step, ctx := build.StartStep(ctx, "parse environment information")
	defer func() { step.End(err) }()
	botID := os.Getenv("SWARMING_BOT_ID")
	prefix := "crossk-"
	if !strings.HasPrefix(botID, "crossk-") {
		return "", errors.Reason("expected SWARMING_BOT_ID to start with %v, instead %v", prefix, botID).Err()
	}
	hn := strings.TrimPrefix(botID, prefix)
	step.SetSummaryMarkdown("hostname: " + hn)

	envVarsLog := step.Log("environment vars")
	for _, e := range os.Environ() {
		envVarsLog.Write([]byte(fmt.Sprintf("%s\n", e)))
	}
	// write luci context
	filePath := os.Getenv("LUCI_CONTEXT")
	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		logging.Infof(ctx, "reading luci context file %s failed: %s", filePath, err)
	} else {
		writer := step.Log("luci_context")
		_, err = writer.Write(fileContents)
		if err != nil {
			logging.Infof(ctx, "writing luci context file contents %s failed: %s", filePath, err)
		}
	}

	return hn, nil
}

func executionSteps(ctx context.Context, input *skylab_test_runner.CFTTestRequest) (err error) {
	step, ctx := build.StartStep(ctx, "execution steps")
	defer func() { step.End(err) }()

	// TODO(https://crbug.com/1165962) publish to result flow here

	hostName, err := parseEnvironment(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to parse environment information").Err()
	}

	//doStep(ctx, input)

	logging.Infof(ctx, "input: %s", input)
	logging.Infof(ctx, "input container metadata: %s", input.ContainerMetadata)

	// TODO (azrahman): Get version and docker key file location from input.
	ctr := runner.CrosToolRunner{
		ContainerMetadata:     input.ContainerMetadata,
		Version:               "azrahman-test",
		DockerKeyFileLocation: "/creds/service_accounts/skylab-drone.json",
	}

	err = ctr.Initialize(ctx)
	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("cros-tool-runner initialization error: %s", err.Error()))
		return errors.Annotate(err, "cros-tool-runner initialization error: ").Err()
	} else {
		logging.Infof(ctx, "CTR initialization passed!")
	}

	// ctx, stop := context.WithCancel(context.Background())
	// defer stop()

	var wg sync.WaitGroup
	wg.Add(1)

	// Start CTR Server
	// stdOutErrReader, err := ctr.StartCTRServer(ctx)
	go func() {
		err = ctr.StartCTRServer(ctx, nil, &wg)
		// if stdOutErrReader != nil {
		// 	go func() {
		// 		logging.Infof(ctx, "stdouterr received. Start writing...")
		// 		common.ReadFromStreams(ctx, stdOutErrReader)
		// 		logging.Infof(ctx, "stdouterr received. Stop writing...")
		// 	}()
		// }
		if err != nil {
			logging.Infof(ctx, "error during starting ctr server: %s", err.Error())
		}
	}()

	// Connect to CTR Server
	serverAddress := "[::]:8082"
	ctrClient, err := ctr.ConnectToCTRServer(ctx, serverAddress)
	if err != nil {
		return errors.Annotate(err, "cros-tool-runner connect to server error: ").Err()
	}
	// Defer CTR Stopping
	// defer func() {

	// 	wg.Wait()
	// }()

	cftCmdOrch := cmdorchestrator.CftCmdOrchestrator{CrosToolRunner: ctr, CftTestRequest: input, ContainerMetadata: *input.ContainerMetadata, ContainerMetadataKey: input.PrimaryDut.ContainerMetadataKey, ContainerImageMap: *input.ContainerMetadata.Containers[input.PrimaryDut.ContainerMetadataKey]}
	err = ProcessTests(ctx, ctr, cftCmdOrch, input, hostName)

	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("Run error: %s", err.Error()))
	} else {
		logging.Infof(ctx, "Run passed!")
	}

	StopCTRServer(ctx, ctr, ctrClient)
	wg.Wait()

	// Upload stuffs to GS
	// gsutil cp -r dir gs://my-bucket
	// cmd := exec.Command("sudo", "gsutil", "cp", "-r", )
	// common.RunCommand(ctx, cmd, subCmd, nil, true)

	return nil
}

func StopCTRServer(ctx context.Context, ctr runner.CrosToolRunner, ctrClient api.CrosToolRunnerContainerServiceClient) {
	err := ctr.StopCTRServer(ctx, ctrClient)
	if err != nil {
		logging.Infof(ctx, "CTR server stopping failed!")
	} else {
		logging.Infof(ctx, "CTR server stopping passed!")
	}
}

func doStep(ctx context.Context, input *skylab_test_runner.CFTTestRequest) (err error) {
	step, ctx := build.StartStep(ctx, "some step")
	defer func() { step.End(err) }()

	//arbitraryGoFunction(ctx) // can make its own sub-steps, too!

	// will show up in logs
	logging.Infof(ctx, "logs to the step")

	// spitting out some proto msg
	outputLog := step.Log("Some Proto")
	marshaller := protojson.MarshalOptions{Multiline: true, Indent: "  "}
	bytes, err := marshaller.Marshal(input)
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("Marshalling %q failed:", "Some proto"), err.Error())
	}
	_, err = outputLog.Write(bytes)
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("Writing %q failed:", "Some proto"), err.Error())
	}

	// setting summary markdown of the step
	step.SetSummaryMarkdown("just what you expect")

	return nil
}

func arbitraryGoFunction(ctx context.Context) (err error) {
	s, ctx := build.StartStep(ctx, "arbitraryGoFunction step")
	defer func() { s.End(err) }()

	logging.Infof(ctx, "logs to the step")
	s.SetSummaryMarkdown("just what you expect")

	// let's make the step purple
	return build.AttachStatus(errors.New("uh oh"), bbpb.Status_INFRA_FAILURE, nil)
}

// Run executes the core logic for cros_test_runner.
func Run(ctx context.Context, input *skylab_test_runner.CFTTestRequest) (err error) {
	if err = logInputs(ctx, input); err != nil {
		return err
	}

	if err = executionSteps(ctx, input); err != nil {
		err = errors.Annotate(err, "execution steps failed").Err()
	}

	return nil
}

func ProcessTests(ctx context.Context, toolRunner runner.CrosToolRunner, cmdOrch cmdorchestrator.CftCmdOrchestrator, input *skylab_test_runner.CFTTestRequest, hostName string) error {
	// // Load dut topology
	// dutTopology, err := cmdOrch.LoadDutTopology(ctx, hostName)
	// if err != nil {
	// 	return err
	// }

	// cmdorchestrator.CftCmdOrchestrator.DutTopology = dutTopology

	// Gcloud login
	err := cmdOrch.GcloudLogin(ctx)
	if err != nil {
		return err
	}

	// // Create Dut Connection
	// //Provision
	// err = cmdOrch.StartDutConnection(ctx, dutTopology)
	// if err != nil {
	// 	return err
	// }

	// // Provision
	// err = cmdOrch.Provision(ctx, dutTopology)
	// if err != nil {
	// 	return err
	// }

	// // Run test
	// err = cmdOrch.ExecuteTests(ctx, dutTopology)
	// if err != nil {
	// 	return err
	// }

	// Publish to GCS
	// err = cmdOrch.PublishResultsToGCS(ctx)
	// if err != nil {
	// 	return err
	// }

	// // Publish to TKO
	// err = cmdOrch.PublishResultsToTKO(ctx)
	// if err != nil {
	// 	return err
	// }

	// Publish to RDB
	err = cmdOrch.PublishResultsToRDB(ctx)
	if err != nil {
		return err
	}

	return nil
}

// func ProcessTests(ctx context.Context, toolRunner runner.Runner, cmdOrch cmdorchestrator.CmdOrchestrator) {
// 	// placeholders
// 	crosDutStartCmd := "foo bar"
// 	crosProvisionStartCmd := "foo bar"
// 	crosTestStartCmd := "foo bar"
// 	crosPublishStartCmd := "foo bar"

// 	// Find Tests
// 	cmdOrch.FindTests(ctx)

// 	// Load DutTopology
// 	cmdOrch.LoadDutTopology(ctx)

// 	// Start cros-dut container
// 	crosDutContainer := runner.Container{ContainerName: "cros-dut", StartCmd: crosDutStartCmd}
// 	toolRunner.StartContainer(ctx, crosDutContainer)

// 	// Start cros-provision container
// 	crosProvisionContainer := runner.Container{ContainerName: "cros-provision", StartCmd: crosProvisionStartCmd}
// 	toolRunner.StartContainer(ctx, crosProvisionContainer)

// 	// Provision
// 	cmdOrch.Provision(ctx)
// 	toolRunner.StopContainer(ctx, crosProvisionContainer)
// 	toolRunner.StopContainer(ctx, crosDutContainer)

// 	// Start cros-test container
// 	crosTestContainer := runner.Container{ContainerName: "cros-test", StartCmd: crosTestStartCmd}
// 	toolRunner.StartContainer(ctx, crosTestContainer)

// 	// Run Tests
// 	cmdOrch.ExecuteTests(ctx)
// 	toolRunner.StopContainer(ctx, crosTestContainer)

// 	// Start cros-publish container
// 	crosPublishContainer := runner.Container{ContainerName: "cros-publish", StartCmd: crosPublishStartCmd}
// 	toolRunner.StartContainer(ctx, crosPublishContainer)

// 	// Publish Results
// 	cmdOrch.PublishResults(ctx)
// 	toolRunner.StopContainer(ctx, crosPublishContainer)

// 	// Stop all outstanding containers
// 	toolRunner.StopAllRunningContainers(ctx)
// }
