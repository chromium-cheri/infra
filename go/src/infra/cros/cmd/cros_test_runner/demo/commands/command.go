package commands

import (
	"context"
	"os/exec"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

type StartContainerServiceCommand struct {
	env *GlobalEnvironment
}

func NewStartContainerServiceCommand(env *GlobalEnvironment) *StartContainerServiceCommand {
	return &StartContainerServiceCommand{env: env}
}

// Execute demos validation of dependencies.
func (c *StartContainerServiceCommand) Execute() error {
	// TODO: ensure cipd and other deps validation
	cmd := exec.Command("cros-tool-runner", "serve")
	_, _, err := RunWithTimeout(c.env.ctx, cmd, time.Second, true)
	if err != nil {
		return err
	}
	// update env sate
	c.env.containerServiceClient = api.NewCrosToolRunnerContainerServiceClient(nil)
	return nil
}

type ShutdownContainerServiceCommand struct {
	env *GlobalEnvironment
}

func (c *ShutdownContainerServiceCommand) Execute() error {
	if c.env.containerServiceClient == nil {
		// TODO log a warning and return
		return nil
	}
	c.env.containerServiceClient.Shutdown(context.Background(), &api.ShutdownRequest{})
	c.env.containerServiceClient = nil
	return nil
}

type StartContainerCommand struct {
	env     *GlobalEnvironment
	request *api.StartTemplatedContainerRequest
}

func (c *StartContainerCommand) Execute() error {
	// TODO: validate
	if c.env.containerServiceClient == nil {
		return errors.New("missing ctrv2 client")
	}
	_, err := c.env.containerServiceClient.StartTemplatedContainer(c.env.ctx, c.request)
	return err
}

type GetContainerCommand struct {
	env           *GlobalEnvironment
	containerName string
	callback      func(*api.GetContainerResponse) error
}

func (c *GetContainerCommand) Execute() error {
	res, err := c.env.containerServiceClient.GetContainer(nil, &api.GetContainerRequest{Name: c.containerName})
	if err != nil {
		return err
	}
	err = c.callback(res)
	return err
}

// StartCrosDutServiceCommand demos a command that uses other commands
type StartCrosDutServiceCommand struct {
	env  *CrosDutEnvironment
	name string
}

func (c *StartCrosDutServiceCommand) Execute() error {
	// TODO populate request
	request := &api.StartTemplatedContainerRequest{Name: c.name}
	cmd := StartContainerCommand{c.env.globalEnv, request}
	err := cmd.Execute()
	if err != nil {
		return err
	}
	callback := func(res *api.GetContainerResponse) error {
		// TODO update env state based on response
		c.env.dutServer = "address based on res"
		c.env.dutClient = api.NewDutServiceClient(nil)
		return nil
	}
	getCmd := GetContainerCommand{c.env.globalEnv, c.name, callback}
	err = getCmd.Execute()
	return err
}

type StartCrosProvisionServiceCommand struct {
	env *CrosProvisionEnvironment
}

func (*StartCrosProvisionServiceCommand) Execute() error {
	// implement similar to StartCrosDutServiceCommand
	return nil
}

type CrosProvisionInstallCommand struct {
	env   *CrosProvisionEnvironment
	input *api.InstallCrosRequest
}

func NewCrosProvisionInstallCommand(env *CrosProvisionEnvironment, input *api.InstallCrosRequest) *CrosProvisionInstallCommand {
	return &CrosProvisionInstallCommand{env: env, input: input}
}

func (c *CrosProvisionInstallCommand) Execute() error {
	_, err := c.env.provisionClient.InstallCros(c.env.globalEnv.ctx, c.input)
	return err
}
