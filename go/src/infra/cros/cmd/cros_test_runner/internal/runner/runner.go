// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package runner

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/config/go/build/api"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc"
)

const (
	ctrCipdPackage = "chromiumos/infra/cros-tool-runner/${platform}"
)

var (
	marshaller = jsonpb.Marshaler{
		Indent:       "  ", // set indent to avoid arbitrary indent (go/go-proto-stability#storing-generated-output)
		OrigName:     true,
		EmitDefaults: true,
	}

	unmarshaller = jsonpb.Unmarshaler{
		AllowUnknownFields: true,
	}
)

type Container struct {
	ContainerName string
	PortMapping   map[string]string
	IsRunning     bool
	StartCmd      string
}

// type Runner interface {
// 	Initialize(ctx context.Context) error
// 	StartContainer(ctx context.Context, container Container) error
// 	StopContainer(ctx context.Context, container Container) error
// 	ListRunningContainers(ctx context.Context) error
// 	StopAllRunningContainers(ctx context.Context) error
// }

type CrosToolRunner struct {
	ContainerMetadata         *api.ContainerMetadata
	Version                   string
	DockerKeyFileLocation     string
	IsInitialized             bool
	CtrPath                   string
	containerMetadataFilePath string
	tempDir                   string
	CtrClient                 test_api.CrosToolRunnerContainerServiceClient
}

func (ctr *CrosToolRunner) Initialize(ctx context.Context) error {
	if ctr.IsInitialized {
		return nil
	}
	var err error
	// Validation
	// if reflect.DeepEqual(ctr.ContainerMetadata, api.ContainerMetadata{}) {
	// 	logging.Infof(ctx, "container metadata is missing")
	// 	return fmt.Errorf("container metadata is missing")
	// }

	// if ctr.Version == "" {
	// 	logging.Infof(ctx, "cros-tool-runner version is missing")
	// 	return fmt.Errorf("cros-tool-runner version is missing")
	// }

	// if ctr.DockerKeyFileLocation == "" {
	// 	logging.Infof(ctx, "cros-tool-runner docker-key-file is missing")
	// 	return fmt.Errorf("cros-tool-runner docker-key-file is missing")
	// }

	// Ensure CTR
	logging.Infof(ctx, fmt.Sprintf("Ensuring CTR"))
	if err = ctr.ensure((ctx)); err != nil {
		logging.Infof(ctx, fmt.Sprintf("Error while ensuring cros-tool-runner: %s", err.Error()))
		return err
	}

	logging.Infof(ctx, fmt.Sprintf("Creating Temp dir"))
	// Create temp dir to be used for all CTR command executions
	if ctr.tempDir == "" {
		ctr.tempDir, err = common.CreateTempDir(ctx, "ctr-temp-dir")
		if err != nil {
			logging.Infof(ctx, fmt.Sprintf("Error while creating temp dir for CTR initialization: %s", err.Error()))
			return err
		}
	}

	// Create container metadata file to be used for all CTR command executions
	if ctr.containerMetadataFilePath == "" {
		ctr.containerMetadataFilePath, err = common.CreateTempFile(ctx, ctr.tempDir, "image_containerMetadata*.json", "", ctr.ContainerMetadata)
		if err != nil {
			logging.Infof(ctx, fmt.Sprintf("Error while creating temp file for container metadata: %s", err.Error()))
			return err
		}
	}

	ctr.IsInitialized = true
	return nil
}

func (ctr *CrosToolRunner) ensure(ctx context.Context) error {
	path, err := os.Executable()
	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("Error while getting path for current executable: %s", err.Error()))
		return err
	}
	cipdRoot := filepath.Dir(path)
	cipdHost := chromeinfra.CIPDServiceURL
	authOpts := chromeinfra.DefaultAuthOptions()
	cipdClient, err := common.CreateCIPDClient(ctx, authOpts, cipdHost, cipdRoot)
	if err != nil {
		logging.Infof(ctx, "Failed to create CIPD client: %s", err.Error())
		return err
	}
	_, err = common.EnsureCIPDPackage(ctx, cipdClient, authOpts, cipdHost, ctrCipdPackage, ctr.Version, "")
	if err != nil {
		logging.Infof(ctx, "Failed to ensure cros-tool-runner: %s", err.Error())
		return err
	}

	ctr.CtrPath = filepath.Join(cipdRoot, "cros-tool-runner")
	return nil
}

// FindTests finds tests for mocking purposes in led testing
func (ctr *CrosToolRunner) FindTests(ctx context.Context, input *test_api.CrosToolRunnerTestFinderRequest) (*test_api.CrosTestFinderResponse, error) {
	step, ctx := build.StartStep(ctx, "call `cros-tool-runner`")
	var err error
	defer func() { step.End(err) }()

	common.WriteProtoToStepLog(ctx, step, input, "request")
	common.WriteProtoToStepLog(ctx, step, ctr.ContainerMetadata, "container metadata")

	subCmd := "test-finder"
	outputProto := &test_api.CrosTestFinderResponse{}

	outputFilePath, err := ctr.run(ctx, step, subCmd, input, &test_api.CrosTestFinderResponse{})
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("%q command run failed", subCmd), err.Error())
		return outputProto, err
	}

	outputFile, err := os.Open(outputFilePath)
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("%q command output file opening failed", subCmd), err.Error())
		return outputProto, err
	}

	if err = unmarshaller.Unmarshal(outputFile, outputProto); err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("%q command response unmarshalling failed", subCmd), err.Error())
		return outputProto, err
	}

	common.WriteProtoToStepLog(ctx, step, outputProto, "response")
	return outputProto, nil
}

func (ctr *CrosToolRunner) run(ctx context.Context, step *build.Step, subCmd string, input proto.Message, output proto.Message) (string, error) {
	var err error
	if !ctr.IsInitialized {
		err := ctr.Initialize(ctx)
		if err != nil {
			logging.Infof(ctx, "Error while initializing cros-tool-runner for cmd %q: %s", subCmd, err.Error())
			return "", err
		}
	}

	inputFilePath, err := common.CreateTempFile(ctx, ctr.tempDir, fmt.Sprintf("%s_request*.json", subCmd), "", input)
	outputFilePath, err := common.CreateTempFile(ctx, ctr.tempDir, fmt.Sprintf("%s_response*.json", subCmd), "", nil)

	cmd := exec.Command("sudo", "--non-interactive", ctr.CtrPath, subCmd, "-docker_key_file", ctr.DockerKeyFileLocation, "-images", ctr.containerMetadataFilePath, "-input", inputFilePath, "-output", outputFilePath)
	common.RunCommand(ctx, cmd, subCmd, nil, true)

	return outputFilePath, err
}

func something(ctx context.Context) {
	cmd := exec.Command("echo", "Hello World!")
	logging.Infof(ctx, fmt.Sprintf("Run cmd: %q", cmd))
	err := cmd.Run()

	if err != nil {
		logging.Infof(ctx, "error found with cmd %q: %s", cmd, err)
	}
}

func (ctr *CrosToolRunner) StartCTRServer(ctx context.Context, writer io.Writer, wg *sync.WaitGroup) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Start cros-tool-runner server"))
	var err error
	defer func() { step.End(err) }()
	writer = step.Log("CTR StdOut")
	if !ctr.IsInitialized {
		ctr.Initialize(ctx)
	}
	// Start the server
	// Background context is required because we do not want step.End to cancel the server process.
	// backgroundCtx := context.Background()
	// context.
	cmd := exec.CommandContext(ctx, "sudo", ctr.CtrPath, "server")
	// TODO (azrahman): Figure out RunCommand1
	err = common.RunCommand1(ctx, cmd, "ctr-start", nil, writer)
	if err != nil {
		return fmt.Errorf("error during ctr-start command: %s", err.Error())
	}
	wg.Done()
	return nil
}

func (ctr *CrosToolRunner) ConnectToCTRServer(ctx context.Context, serverAddress string) (test_api.CrosToolRunnerContainerServiceClient, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Connect to cros-tool-runner server"))
	var err error
	defer func() { step.End(err) }()
	// connect
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with ctr server at %s: %s", serverAddress, err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Connected with Ctr service")

	ctrClient := test_api.NewCrosToolRunnerContainerServiceClient(conn)
	if ctrClient == nil {
		log.Fatal("CrosToolRunnerContainerServiceClient is nil")
	}

	ctr.CtrClient = ctrClient

	return ctrClient, nil
}

func (ctr *CrosToolRunner) StopCTRServer(ctx context.Context, ctrClient test_api.CrosToolRunnerContainerServiceClient) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Stop cros-tool-runner server"))
	var err error
	defer func() { step.End(err) }()

	// Stop the server
	req := test_api.ShutdownRequest{}
	common.WriteProtoToStepLog(ctx, step, &req, "StopServerRequest")
	resp, err := ctrClient.Shutdown(ctx, &req, grpc.EmptyCallOption{})
	if err != nil {
		return errors.Annotate(err, "error during stopping ctr server").Err()
	}

	common.WriteProtoToStepLog(ctx, step, resp, "StopServerResponse")
	logging.Infof(ctx, "Successfully stopped ctr server")
	//logging.Infof(ctx, "Resp recieved: %s", resp.String())

	return nil
}

func (ctr *CrosToolRunner) StartContainer(ctx context.Context, startContainerReq test_api.StartContainerRequest) (*test_api.StartContainerResponse, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Start container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	common.LogExecutionDetails(ctx, step, startContainerReq.StartCommand)
	common.WriteProtoToStepLog(ctx, step, &startContainerReq, "StartContainerRequest")
	// Initialize/start the container
	resp, err := ctr.CtrClient.StartContainer(ctx, &startContainerReq, grpc.EmptyCallOption{})
	if err != nil {
		return nil, errors.Annotate(err, "error during starting container").Err()
	}
	common.WriteProtoToStepLog(ctx, step, resp, "StartContainerResponse")
	logging.Infof(ctx, "Successfully started container")
	logging.Infof(ctx, "Resp recieved: %s", resp.String())
	return resp, nil
}

func (ctr *CrosToolRunner) StartContainerDocker(ctx context.Context, startContainerReq test_api.StartContainerRequest, envVars []string) (*test_api.StartContainerResponse, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Start container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	common.LogExecutionDetails(ctx, step, startContainerReq.StartCommand)
	common.WriteProtoToStepLog(ctx, step, &startContainerReq, "StartContainerRequest")
	// Initialize/start the container
	cmd := []string{"run", "-d", "--rm", "-P", "--name", startContainerReq.Name, "--network", startContainerReq.AdditionalOptions.Network}
	for _, v := range startContainerReq.AdditionalOptions.Volume {
		cmd = append(cmd, "--volume", v)
	}

	for _, vars := range envVars {
		cmd = append(cmd, vars)
	}

	cmd = append(cmd, startContainerReq.ContainerImage)
	cmd = append(cmd, startContainerReq.StartCommand...)

	cmd1 := exec.CommandContext(ctx, "docker", cmd...)
	common.LogExecutionDetails(ctx, step, cmd1.Args)
	_, _, err = common.RunCommand(ctx, cmd1, "docker-stop-container", nil, false)
	if err != nil {
		return nil, errors.Annotate(err, "error during starting container").Err()
	}
	//common.WriteProtoToStepLog(ctx, step, resp, "StartContainerResponse")
	logging.Infof(ctx, "Successfully started container")
	//logging.Infof(ctx, "Resp recieved: %s", resp.String())
	return &test_api.StartContainerResponse{}, nil
}

func (ctr *CrosToolRunner) StartTemplatedContainer(ctx context.Context, startContainerReq test_api.StartTemplatedContainerRequest) (*test_api.StartContainerResponse, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Start templated container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	//common.LogExecutionDetails(ctx, step, startContainerReq.StartCommand)
	// Initialize/start the container

	common.WriteProtoToStepLog(ctx, step, &startContainerReq, "StartTemplatedContainerRequest")
	resp, err := ctr.CtrClient.StartTemplatedContainer(ctx, &startContainerReq, grpc.EmptyCallOption{})
	common.WriteProtoToStepLog(ctx, step, resp, "StartTemplatedContainerResponse")
	if err != nil {
		return nil, errors.Annotate(err, "error during starting templated container").Err()
	}
	logging.Infof(ctx, "Successfully started templated container")
	logging.Infof(ctx, "Resp recieved: %s", resp.String())
	return resp, nil
}

func (ctr *CrosToolRunner) StopContainer(ctx context.Context, startContainerReq test_api.StartContainerRequest) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("Docker: Stop container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	// Start the server
	cmd := exec.CommandContext(ctx, "sudo", "docker", "stop", startContainerReq.Name)
	common.LogExecutionDetails(ctx, step, cmd.Args)
	_, _, err = common.RunCommand(ctx, cmd, "docker-stop-container", nil, false)
	if err != nil {
		return fmt.Errorf("error during stopping container %s: %s", startContainerReq.Name, err.Error())
	}
	return nil
}

func (ctr *CrosToolRunner) StopTemplatedContainer(ctx context.Context, startContainerReq test_api.StartTemplatedContainerRequest) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("Docker: Stop templated container %s", startContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	// Start the server
	cmd := exec.CommandContext(ctx, "sudo", "docker", "stop", startContainerReq.Name)
	common.LogExecutionDetails(ctx, step, cmd.Args)
	_, _, err = common.RunCommand(ctx, cmd, "docker-stop-templated-container", nil, false)
	if err != nil {
		return fmt.Errorf("error during stopping templated container %s: %s", startContainerReq.Name, err.Error())
	}
	return nil
}

func (ctr *CrosToolRunner) GetContainer(ctx context.Context, getContainerReq test_api.GetContainerRequest) (*test_api.GetContainerResponse, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Get container %s", getContainerReq.Name))
	var err error
	defer func() { step.End(err) }()
	//common.LogExecutionDetails(ctx, step, startContainerReq.StartCommand)
	// Initialize/start the container

	common.WriteProtoToStepLog(ctx, step, &getContainerReq, "GetContainerRequest")
	resp, err := ctr.CtrClient.GetContainer(ctx, &getContainerReq, grpc.EmptyCallOption{})
	common.WriteProtoToStepLog(ctx, step, resp, "GetContainerResponse")
	if err != nil {
		return nil, errors.Annotate(err, "error during getting container").Err()
	}
	logging.Infof(ctx, "Successfully got container")
	logging.Infof(ctx, "Resp recieved: %s", resp.String())
	return resp, nil
}

func (ctr *CrosToolRunner) GcloudAuth(ctx context.Context) (*test_api.LoginRegistryResponse, error) {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Auth Gcloud with user %s", "oauth2accesstoken"))
	var err error
	defer func() { step.End(err) }()

	extension := test_api.LoginRegistryExtensions{GcloudAuthServiceAccountArgs: []string{"--key-file", ctr.DockerKeyFileLocation}}
	loginReq := test_api.LoginRegistryRequest{Username: "oauth2accesstoken", Password: "$(gcloud auth print-access-token)", Registry: "us-docker.pkg.dev", Extensions: &extension}
	//common.LogExecutionDetails(ctx, step, startContainerReq.StartCommand)
	common.WriteProtoToStepLog(ctx, step, &loginReq, "LoginRegistryRequest")
	// Initialize/start the container
	resp, err := ctr.CtrClient.LoginRegistry(ctx, &loginReq, grpc.EmptyCallOption{})
	if err != nil {
		return nil, errors.Annotate(err, "error during starting templated container").Err()
	}
	common.WriteProtoToStepLog(ctx, step, resp, "LoginRegistryResponse")
	log.Printf("Successfully logged in: %s", resp.GetMessage())
	log.Printf("Resp recieved: %s", resp.String())
	return resp, nil
}

func (ctr *CrosToolRunner) ListRunningContainers(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: List all running containers"))
	var err error
	defer func() { step.End(err) }()
	cmd := []string{"sudo mocked-cmd"}
	common.LogExecutionDetails(ctx, step, cmd)
	// List all running containers
	return err
}

func (ctr *CrosToolRunner) StopAllRunningContainers(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: List all running containers"))
	var err error
	defer func() { step.End(err) }()
	cmd := []string{"sudo mocked-cmd"}
	common.LogExecutionDetails(ctx, step, cmd)
	// Stop all running containers
	return nil
}
