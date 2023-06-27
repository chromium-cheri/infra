// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executors

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

// CrosVMProvisionExecutor represents executor for all cros-provision related commands.
type CrosVMProvisionExecutor struct {
	*interfaces.AbstractExecutor

	Container                    interfaces.ContainerInterface
	CrosVMProvisionServiceClient testapi.GenericProvisionServiceClient
	ServerAddress                string
}

// NewCrosVMProvisionExecutor creates a new CrosVMProvisionExecutor object.
func NewCrosVMProvisionExecutor(container interfaces.ContainerInterface) *CrosVMProvisionExecutor {
	absExec := interfaces.NewAbstractExecutor(CrosProvisionExecutorType)
	return &CrosVMProvisionExecutor{AbstractExecutor: absExec, Container: container}
}

// ExecuteCommand will execute relevant steps based on commmand type.
func (ex *CrosVMProvisionExecutor) ExecuteCommand(
	ctx context.Context,
	cmdInterface interfaces.CommandInterface) error {

	switch cmd := cmdInterface.(type) {
	case *commands.VMProvisionServiceStartCmd:
		return ex.vmprovisionStartCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf(
			"Command type %s is not supported by %s executor type!",
			cmd.GetCommandType(),
			ex.GetExecutorType())
	}
}

// testStartCommandExecution executes the test server start command.
func (ex *CrosVMProvisionExecutor) vmprovisionStartCommandExecution(
	ctx context.Context,
	cmd *commands.VMProvisionServiceStartCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "VM Provision service start")
	defer func() { step.End(err) }()

	err = ex.Start(ctx)
	logErr := common.WriteContainerLogToStepLog(ctx, ex.Container, step, "vm-provision log")
	if err != nil {
		return errors.Annotate(err, "Start vm provision service cmd err: ").Err()
	}
	if logErr != nil {
		logging.Infof(ctx, "error during writing vm-provision log contents: %s", err)
	}

	return err
}

// Start starts the cros-test server.
func (ex *CrosVMProvisionExecutor) Start(ctx context.Context) error {
	template := &api.Template{
		Container: &api.Template_Generic{
			Generic: &testapi.GenericTemplate{DockerArtifactDir: "/tmp/vm-provision", BinaryName: "vm-provision", BinaryArgs: []string{"-port", "0"}},
		},
	}

	// Process container.
	serverAddress, err := ex.Container.ProcessContainer(ctx, template)
	if err != nil {
		return errors.Annotate(err, "error processing container: ").Err()
	}

	ex.ServerAddress = serverAddress

	// Connect with the service.
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(
			ctx,
			"error during connecting with vm-provision server at %s: %s",
			serverAddress,
			err.Error())
		return err
	}
	logging.Infof(ctx, "Connected with vm-provision service.")

	// Create new client.
	testClient := api.NewGenericProvisionServiceClient(conn)
	if testClient == nil {
		return fmt.Errorf("crosVMProvisionServiceClient is nil")
	}

	ex.CrosVMProvisionServiceClient = testClient

	return nil
}
