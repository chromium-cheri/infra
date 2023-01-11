package commands

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
)

type GlobalEnvironment struct {
	ctx context.Context
	// buildInvocationId is build bucket id, populated when the environment is created
	buildInvocationId string
	// containerServiceClient is the grpc client to CTRv2 server, populated after
	// the server has started
	containerServiceClient api.CrosToolRunnerContainerServiceClient
}

func NewGlobalEnvironment(ctx context.Context, buildInvocationId string) *GlobalEnvironment {
	return &GlobalEnvironment{ctx: ctx, buildInvocationId: buildInvocationId}
}

// Setup for GlobalEnvironment is noop
func (*GlobalEnvironment) Setup() error {
	return nil
}

// Teardown for GlobalEnvironment is to shutdown containerServiceClient
func (e *GlobalEnvironment) Teardown() error {
	if e.containerServiceClient != nil {
		cmd := ShutdownContainerServiceCommand{env: e}
		return cmd.Execute()
	}
	return nil
}

// CrosDutEnvironment demos Setup to use commands and hierarchical environment
// to show dependencies. (dependencies are validated in individual commands)
type CrosDutEnvironment struct {
	globalEnv *GlobalEnvironment
	dutServer string               // dutServer is the address of cros-dut service
	dutClient api.DutServiceClient // dutClient is the grpc client to cros-dut
}

func NewCrosDutEnvironment(globalEnv *GlobalEnvironment) *CrosDutEnvironment {
	return &CrosDutEnvironment{globalEnv: globalEnv}
}

func (e *CrosDutEnvironment) Setup() error {
	cmd := StartCrosDutServiceCommand{e, e.globalEnv.buildInvocationId + "_cros-dut"}
	return cmd.Execute()
}

func (e *CrosDutEnvironment) Teardown() error {
	e.dutServer = ""
	e.dutClient = nil
	return nil
}

type CrosProvisionEnvironment struct {
	globalEnv       *GlobalEnvironment
	crosDutEnv      *CrosDutEnvironment
	provisionServer string // provisionServer is the address of cros-provision service
	provisionClient api.ProvisionServiceClient
}

func NewCrosProvisionEnvironment(globalEnv *GlobalEnvironment, crosDutEnv *CrosDutEnvironment) *CrosProvisionEnvironment {
	return &CrosProvisionEnvironment{globalEnv: globalEnv, crosDutEnv: crosDutEnv}
}

func (e *CrosProvisionEnvironment) Setup() error {
	// TODO implement similar to CrosDut
	return nil
}

func (e *CrosProvisionEnvironment) Teardown() error {
	e.provisionServer = ""
	e.provisionClient = nil
	return nil
}
