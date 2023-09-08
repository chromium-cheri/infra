// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executors

import (
	"context"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/internal/commands"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

// AndroidProvisionExecutor represents executor for all android provision related commands.
type AndroidProvisionExecutor struct {
	*interfaces.AbstractExecutor

	Container                     interfaces.ContainerInterface
	AndroidProvisionServiceClient testapi.GenericProvisionServiceClient
	ServerAddress                 string
}

// NewAndroidProvisionExecutor creates a new AndroidProvisionExecutor object.
func NewAndroidProvisionExecutor(container interfaces.ContainerInterface) *AndroidProvisionExecutor {
	absExec := interfaces.NewAbstractExecutor(AndroidProvisionExecutorType)
	return &AndroidProvisionExecutor{AbstractExecutor: absExec, Container: container}
}

// ExecuteCommand will execute relevant steps based on command type.
func (ex *AndroidProvisionExecutor) ExecuteCommand(
	ctx context.Context,
	cmdInterface interfaces.CommandInterface) error {

	switch cmd := cmdInterface.(type) {
	case *commands.AndroidProvisionServiceStartCmd:
		return ex.androidProvisionStartCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf(
			"Command type %s is not supported by %s executor type!",
			cmd.GetCommandType(),
			ex.GetExecutorType())
	}
}

// androidProvisionStartCommandExecution executes the android-provision server start command.
func (ex *AndroidProvisionExecutor) androidProvisionStartCommandExecution(
	ctx context.Context,
	cmd *commands.AndroidProvisionServiceStartCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "Android Provision service start")
	defer func() { step.End(err) }()

	err = ex.Start(ctx)
	logErr := common.WriteContainerLogToStepLog(ctx, ex.Container, step, "android-provision log")
	if err != nil {
		return errors.Annotate(err, "Start android provision service cmd err: ").Err()
	}
	if logErr != nil {
		logging.Infof(ctx, "error during writing android-provision log contents: %s", err)
	}

	return err
}

// Start starts the android-provision server.
func (ex *AndroidProvisionExecutor) Start(ctx context.Context) error {

	template := &api.Template{Container: &api.Template_Generic{
		Generic: &testapi.GenericTemplate{
			DockerArtifactDir: "/tmp/android-provision",
			BinaryName:        "android-provision",
			BinaryArgs: []string{
				"server",
				"-port", "0",
			},
			AdditionalVolumes: []string{
				"/creds:/creds",
			},
		},
	}}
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
			"error during connecting with android-provision server at %s: %s",
			serverAddress,
			err.Error())
		return err
	}
	logging.Infof(ctx, "Connected with android-provision service.")

	// Create new client.
	androidProvisionClient := api.NewGenericProvisionServiceClient(conn)
	if androidProvisionClient == nil {
		return fmt.Errorf("androidProvisionServiceClient is nil")
	}

	ex.AndroidProvisionServiceClient = androidProvisionClient

	return nil
}
