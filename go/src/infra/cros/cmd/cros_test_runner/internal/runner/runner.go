// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package runner

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/config/go/build/api"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/luciexe/build"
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

type Runner interface {
	Initialize(ctx context.Context) error
	StartContainer(ctx context.Context, container Container) error
	StopContainer(ctx context.Context, container Container) error
	ListRunningContainers(ctx context.Context) error
	StopAllRunningContainers(ctx context.Context) error
}

type CrosToolRunner struct {
	ContainerMetadata         api.ContainerMetadata
	Version                   string
	DockerKeyFileLocation     string
	isInitialized             bool
	ctrPath                   string
	containerMetadataFilePath string
	tempDir                   string
}

func (ctr *CrosToolRunner) Initialize(ctx context.Context) error {
	if ctr.isInitialized {
		return nil
	}
	var err error
	// Validation
	if reflect.DeepEqual(ctr.ContainerMetadata, api.ContainerMetadata{}) {
		logging.Infof(ctx, "container metadata is missing")
		return fmt.Errorf("container metadata is missing")
	}

	if ctr.Version == "" {
		logging.Infof(ctx, "cros-tool-runner version is missing")
		return fmt.Errorf("cros-tool-runner version is missing")
	}

	if ctr.DockerKeyFileLocation == "" {
		logging.Infof(ctx, "cros-tool-runner docker-key-file is missing")
		return fmt.Errorf("cros-tool-runner docker-key-file is missing")
	}

	// Ensure CTR
	if err = ctr.ensure((ctx)); err != nil {
		logging.Infof(ctx, fmt.Sprintf("Error while ensuring cros-tool-runner: %s", err.Error()))
		return err
	}

	// Create temp dir to be used for all CTR command executions
	if ctr.tempDir == "" {
		ctr.tempDir, err = common.CreateTempDir(ctx)
		if err != nil {
			logging.Infof(ctx, fmt.Sprintf("Error while creating temp dir for CTR initialization: %s", err.Error()))
			return err
		}
	}

	// Create container metadata file to be used for all CTR command executions
	if ctr.containerMetadataFilePath == "" {
		ctr.containerMetadataFilePath, err = common.CreateTempFile(ctx, ctr.tempDir, "image_containerMetadata*.json", "", &ctr.ContainerMetadata)
		if err != nil {
			logging.Infof(ctx, fmt.Sprintf("Error while creating temp file for container metadata: %s", err.Error()))
			return err
		}
	}

	ctr.isInitialized = true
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

	ctr.ctrPath = filepath.Join(cipdRoot, "cros-tool-runner")
	return nil
}

// FindTests finds tests for mocking purposes in led testing
func (ctr *CrosToolRunner) FindTests(ctx context.Context, input *test_api.CrosToolRunnerTestFinderRequest) (*test_api.CrosTestFinderResponse, error) {
	step, ctx := build.StartStep(ctx, "call `cros-tool-runner`")
	var err error
	defer func() { step.End(err) }()

	common.LogProto(ctx, step, input, "request")
	common.LogProto(ctx, step, &ctr.ContainerMetadata, "container metadata")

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

	common.LogProto(ctx, step, outputProto, "response")
	return outputProto, nil
}

func (ctr *CrosToolRunner) run(ctx context.Context, step *build.Step, subCmd string, input proto.Message, output proto.Message) (string, error) {
	var err error
	if !ctr.isInitialized {
		err := ctr.Initialize(ctx)
		if err != nil {
			logging.Infof(ctx, "Error while initializing cros-tool-runner for cmd %q: %s", subCmd, err.Error())
			return "", err
		}
	}

	inputFilePath, err := common.CreateTempFile(ctx, ctr.tempDir, fmt.Sprintf("%s_request*.json", subCmd), "", input)
	outputFilePath, err := common.CreateTempFile(ctx, ctr.tempDir, fmt.Sprintf("%s_response*.json", subCmd), "", nil)

	cmd := exec.Command("sudo", "--non-interactive", ctr.ctrPath, subCmd, "-docker_key_file", ctr.DockerKeyFileLocation, "-images", ctr.containerMetadataFilePath, "-input", inputFilePath, "-output", outputFilePath)
	common.RunCommand(ctx, subCmd, cmd)

	return outputFilePath, err
}

func (ctr *CrosToolRunner) StartContainer(ctx context.Context, container Container) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Start container %s", container.ContainerName))
	var err error
	defer func() { step.End(err) }()
	common.LogExecutionDetails(ctx, step, container.StartCmd)
	// Initialize/start the container
	return err
}

func (ctr *CrosToolRunner) StopContainer(ctx context.Context, container Container) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: Stop container %s", container.ContainerName))
	var err error
	defer func() { step.End(err) }()
	common.LogExecutionDetails(ctx, step, container.StartCmd)
	// Stop/remove the container
	return err
}

func (ctr *CrosToolRunner) ListRunningContainers(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: List all running containers"))
	var err error
	defer func() { step.End(err) }()
	cmd := "sudo mocked-cmd"
	common.LogExecutionDetails(ctx, step, cmd)
	// List all running containers
	return err
}

func (ctr *CrosToolRunner) StopAllRunningContainers(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, fmt.Sprintf("CrosToolRunner: List all running containers"))
	var err error
	defer func() { step.End(err) }()
	cmd := "sudo mocked-cmd"
	common.LogExecutionDetails(ctx, step, cmd)
	// Stop all running containers
	return nil
}
