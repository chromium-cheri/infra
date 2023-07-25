// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common_executors

import (
	"context"
	"fmt"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/common_commands"
	"infra/cros/cmd/common_lib/containers"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/common_lib/tools/crostoolrunner"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// ContainerExecutor represents executor
// for all container related commands.
type ContainerExecutor struct {
	*interfaces.AbstractExecutor

	Ctr *crostoolrunner.CrosToolRunner
}

func NewContainerExecutor(ctr *crostoolrunner.CrosToolRunner) *ContainerExecutor {
	absExec := interfaces.NewAbstractExecutor(ContainerExecutorType)
	return &ContainerExecutor{AbstractExecutor: absExec, Ctr: ctr}
}

func (ex *ContainerExecutor) ExecuteCommand(ctx context.Context, cmdInterface interfaces.CommandInterface) error {
	switch cmd := cmdInterface.(type) {
	case *common_commands.ContainerStartCmd:
		return ex.startContainerCommandExecution(ctx, cmd)

	default:
		return fmt.Errorf(
			"Command type %s, %T, %v is not supported by %s executor type!",
			cmd.GetCommandType(),
			cmdInterface,
			cmdInterface,
			ex.GetExecutorType())
	}

	return nil
}

// startContainerCommandExecution executes the container start command.
func (ex *ContainerExecutor) startContainerCommandExecution(
	ctx context.Context,
	cmd *common_commands.ContainerStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, fmt.Sprintf("Container Start: %s", cmd.ContainerRequest.DynamicIdentifier))
	defer func() { step.End(err) }()

	containerInstance, endpoint, err := ex.Start(ctx, cmd.ContainerImage, cmd.ContainerRequest)
	cmd.ContainerInstance = containerInstance
	cmd.Endpoint = endpoint
	logErr := common.WriteContainerLogToStepLog(ctx, containerInstance, step, fmt.Sprintf("%s log", cmd.ContainerRequest.DynamicIdentifier))
	if err != nil {
		return errors.Annotate(err, "Start container cmd err: ").Err()
	}
	if logErr != nil {
		logging.Infof(ctx, "error during writing container %s log contents: %s", cmd.ContainerRequest.DynamicIdentifier, err)
	}

	return err
}

// Start starts the container.
func (ex *ContainerExecutor) Start(
	ctx context.Context,
	containerImage string,
	request *skylab_test_runner.ContainerRequest) (interfaces.ContainerInterface, *labapi.IpEndpoint, error) {

	if request == nil {
		return nil, nil, fmt.Errorf("Cannot start container with nil container request.")
	}

	containerInstance := containers.NewContainer(
		interfaces.ContainerType(request.DynamicIdentifier),
		request.DynamicIdentifier,
		containerImage,
		ex.Ctr,
		true)

	// Process container.
	serverAddress, err := containerInstance.ProcessContainer(ctx, request.Container)
	if err != nil {
		return nil, nil, errors.Annotate(err, "error processing container: ").Err()
	}
	endpoint, err := common.GetIpEndpoint(serverAddress)
	if err != nil {
		return nil, nil, err
	}

	return containerInstance, endpoint, nil
}
