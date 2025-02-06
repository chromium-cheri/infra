// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executors

import (
	"context"
	"fmt"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	"infra/libs/vmlab"
	vmlabapi "infra/libs/vmlab/api"
)

// CrosDutVMExecutor implements the execution of the steps defined in supported
// DutVm-related commands.
type CrosDutVMExecutor struct {
	*interfaces.AbstractExecutor

	// Dependencies for Injection
	Container   interfaces.ContainerInterface
	ImageAPI    vmlabapi.ImageApi
	InstanceAPI vmlabapi.InstanceApi
}

func NewCrosDutVMExecutor(container interfaces.ContainerInterface) *CrosDutVMExecutor {
	absExec := interfaces.NewAbstractExecutor(CrosDutVMExecutorType)
	return &CrosDutVMExecutor{AbstractExecutor: absExec, Container: container}
}

// getImageAPI takes a provider id and returns the image API interface
func (ex *CrosDutVMExecutor) getImageAPI() (vmlabapi.ImageApi, error) {
	var err error
	if ex.ImageAPI == nil {
		ex.ImageAPI, err = vmlab.NewImageApi(vmlabapi.ProviderId_CLOUDSDK)
	}
	return ex.ImageAPI, err
}

func (ex *CrosDutVMExecutor) ExecuteCommand(
	ctx context.Context,
	cmdInterface interfaces.CommandInterface) error {

	switch cmd := cmdInterface.(type) {
	case *commands.DutVMGetImageCmd:
		return ex.vmGetImageCommandExecution(ctx, cmd)
	// For MVP, cros-dut container is the same for both HW and VM tests. In future
	// VM tests may have a dedicated cros-dut-vm container.
	case *commands.DutServiceStartCmd:
		return ex.dutStartCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf("command type %s is not supported by %s executor type", cmd.GetCommandType(), ex.GetExecutorType())
	}
}

// vmGetImageCommandExecution executes the "Get Dut VM GCE image" step.
func (ex *CrosDutVMExecutor) vmGetImageCommandExecution(
	ctx context.Context,
	cmd *commands.DutVMGetImageCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "Get Dut VM GCE image")
	defer func() { step.End(err) }()

	imageAPI, err := ex.getImageAPI()
	if err != nil {
		return err
	}

	buildPath := cmd.Build
	logging.Infof(ctx, "call VMLab to get GCE image based on build path in CftTestRequest: %s, ", buildPath)
	// For MVP, this call may take minutes: If image doesn't exist, GetImage
	// will create an image on the fly.
	gceImage, err := imageAPI.GetImage(buildPath, true)

	if gceImage != nil {
		logging.Infof(ctx, "got gceImage from VMLab: %v", gceImage)
	}
	cmd.DutVMGceImage = gceImage
	return err
}

// dutStartCommandExecution executes the "Start Dut service" step. This is
// mostly the same as how to start dut service for HW tests, with the exception
// that the cache server address needs to be switched from localhost to an IP
// address in order to be accessible from the Dut VM.
func (ex *CrosDutVMExecutor) dutStartCommandExecution(
	ctx context.Context,
	cmd *commands.DutServiceStartCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "Dut service start")
	defer func() { step.End(err) }()

	template := &testapi.Template{
		Container: &testapi.Template_CrosDut{
			CrosDut: &testapi.CrosDutTemplate{
				CacheServer: cmd.CacheServerAddress,
				DutAddress:  cmd.DutSSHAddress,
			},
		},
	}

	// Process container.
	serverAddress, err := ex.Container.ProcessContainer(ctx, template)
	if err != nil {
		return errors.Annotate(err, "error processing container: ").Err()
	}

	// Process dut server address.
	dutServerAddress, err := common.GetIPEndpoint(serverAddress)

	logging.Infof(ctx, "Cros-dut started at address: %v", dutServerAddress)
	cmd.DutServerAddress = dutServerAddress
	return err
}
