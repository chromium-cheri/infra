package scripts

import (
	"context"
	"errors"
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	"infra/cros/cmd/cros_test_runner/demo/commands"
)

type Command interface {
	Execute() error
}

// Teardownable demos defining ad-hoc interface on the consumer side
// go/go-style/decisions#interfaces
type Teardownable interface {
	Teardown() error
}

type HardwareTestConfig struct {
	bbId               string
	ctx                context.Context
	installCrosRequest *api.InstallCrosRequest
}

type HardwareTestScript struct {
	configs HardwareTestConfig // configs hold internal configurations and external arguments
}

// Run demos that a script can be a script of commands and environment setups and teardowns
// It may remove the complexity of type registration and instantiation.
func (s *HardwareTestScript) Run() error {
	globalEnv := commands.NewGlobalEnvironment(s.configs.ctx, s.configs.bbId)
	err := globalEnv.Setup()
	if err != nil {
		return s.teardown(globalEnv)
	}
	err = commands.NewStartContainerServiceCommand(globalEnv).Execute()
	if err != nil {
		return s.teardown(globalEnv)
	}
	crosDutEnv := commands.NewCrosDutEnvironment(globalEnv)
	err = crosDutEnv.Setup()
	if err != nil {
		return s.teardown(crosDutEnv, globalEnv)
	}
	crosProvisionEnv := commands.NewCrosProvisionEnvironment(globalEnv, crosDutEnv)
	err = crosProvisionEnv.Setup()
	if err != nil {
		return s.teardown(crosProvisionEnv, crosDutEnv, globalEnv)
	}
	provision := commands.NewCrosProvisionInstallCommand(crosProvisionEnv, s.configs.installCrosRequest)
	err = provision.Execute()
	if err != nil {
		return s.teardown(crosProvisionEnv, crosDutEnv, globalEnv)
	}

	return s.teardown(crosProvisionEnv, crosDutEnv, globalEnv)
}

// teardown calls env.teardown in order of given execution environments
func (s *HardwareTestScript) teardown(envs ...Teardownable) error {
	errs := make([]error, 0)
	for _, env := range envs {
		err := env.Teardown()
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.New(fmt.Sprintf("%v", errs))
}
