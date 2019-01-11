// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/strpair"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/internal/flagx"
	"infra/cmd/skylab/internal/site"
)

// CreateTest subcommand: create a test task.
var CreateTest = &subcommands.Command{
	UsageLine: "create-test {-board BOARD | -model MODEL} -pool POOL -image IMAGE [-client-test] TEST_NAME [SWARMING_DIMENSION_KEY:VALUE...]",
	ShortDesc: "Create a test task, with the given test name and swarming dimensions",
	LongDesc:  "Create a test task, with the given test name and swarming dimensions. [Under development, arguments subject to change]",
	CommandRun: func() subcommands.CommandRun {
		c := &createTestRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.unsafe, "unsafe", false, "Bypass checks for commandline arguments. May result in impossible or overly agressive swarming tasks. For advanced users only.")
		c.Flags.BoolVar(&c.client, "client-test", false, "Task is a client-side test.")
		// TODO(akeshet): Rename this to a more user-facing flag, like "image"?
		c.Flags.StringVar(&c.image, "image", "", "Fully specified image name to run test against, e.g. reef-canary/R73-11580.0.0")
		c.Flags.Var(flagx.NewCommaList(&c.provisionable), "provision", "Comma-separated list of fully-specified provisionable labels, in the form provisionable-foo:bar. For advanced users only.")
		c.Flags.StringVar(&c.board, "board", "", "Board to run test on.")
		c.Flags.StringVar(&c.model, "model", "", "Model to run test on.")
		// TODO(akeshet): Decide on whether these should be specified in their proto
		// format (e.g. DUT_POOL_BVT) or in a human readable format, e.g. bvt. Provide a
		// list of common choices.
		c.Flags.StringVar(&c.pool, "pool", "", "Device pool to run test on.")
		return c
	},
}

type createTestRun struct {
	subcommands.CommandRunBase
	authFlags     authcli.Flags
	envFlags      envFlags
	unsafe        bool
	client        bool
	image         string
	provisionable []string
	board         string
	model         string
	pool          string
}

// validateArgs ensures that the command line arguments are
func (c *createTestRun) validateArgs() error {
	if c.board == "" && c.model == "" {
		return errors.New("supply a -board or a -model")
	}

	if c.pool == "" {
		return errors.New("supply a -pool")
	}

	if c.image == "" {
		return errors.New("supply a -image")
	}

	return nil
}

func (c *createTestRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s create-test: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *createTestRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.Flags.NArg() == 0 {
		return errors.New("not enough arguments, no test name specified")
	}

	if !c.unsafe {
		if err := c.validateArgs(); err != nil {
			return err
		}
	}

	taskName := c.Flags.Arg(0)
	userDimensions := c.Flags.Args()[1:]

	dimensions := make([]string, 2)
	dimensions[0] = "pool:ChromeOSSkylab"
	dimensions[1] = "dut_state:ready"
	if c.board != "" {
		dimensions = append(dimensions, "label-board:"+c.board)
	}
	if c.model != "" {
		dimensions = append(dimensions, "label-model:"+c.model)
	}
	if c.pool != "" {
		dimensions = append(dimensions, "label-pool:"+c.pool)
	}

	dimensions = append(dimensions, userDimensions...)

	provisionableLabels := c.provisionable
	if c.image != "" {
		provisionableLabels = append(provisionableLabels, "provisionable-cros-version:"+c.image)
	}

	e := c.envFlags.Env()

	logdogURL := generateAnnotationURL(e)
	slices, err := getSlices(taskName, c.client, logdogURL, c.provisionable, dimensions)
	if err != nil {
		return errors.Annotate(err, "unable to create task slices").Err()
	}

	req := &swarming.SwarmingRpcsNewTaskRequest{
		Name: taskName,
		// TODO(akeshet): Add command line argument for specifying additional tags.
		Tags:       []string{"skylab-tool:create-test"},
		TaskSlices: slices,
		Priority:   1,
	}

	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, e)
	if err != nil {
		return err
	}

	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	_, err = s.Tasks.New(req).Context(ctx).Do()
	if err != nil {
		return errors.Annotate(err, "failed to create task").Err()
	}
	return nil
}

// getSlices generates and returns the set of swarming task slices for the given test task.
func getSlices(taskName string, clientTest bool, logdogURL string, provisionableLabels []string,
	dimensions []string) ([]*swarming.SwarmingRpcsTaskSlice, error) {
	// TODO(akeshet): Add an argument to getSlices to plumb in keyvals JSON.
	keyvalsJSON := ""
	s0cmd := skylabWorkerCommand(taskName, clientTest, keyvalsJSON, logdogURL)
	s0Dims := make([]*swarming.SwarmingRpcsStringPair, len(dimensions)+len(provisionableLabels))
	for i, dim := range dimensions {
		k, v := strpair.Parse(dim)
		if v == "" {
			return nil, fmt.Errorf("malformed dimension with key '%s' has no value", k)
		}		
		s0Dims[i] = &swarming.SwarmingRpcsStringPair{Key: k, Value: v}
	}
	for i, p := range provisionableLabels {
		k, v := strpair.Parse(p)
		if v == "" {
			return nil, fmt.Errorf("malformed provisionable label with key '%s' has no value", k)
		}
		s0Dims[i+len(dimensions)] = &swarming.SwarmingRpcsStringPair{Key: k, Value: v}
	}

	s0 := &swarming.SwarmingRpcsTaskSlice{
		// TODO(akeshet): Determine correct expiration time.
		ExpirationSecs:  30,
		WaitForCapacity: false,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Command:    s0cmd,
			Dimensions: s0Dims,
			// TODO(akeshet): Make execution timeout a commandline argument.
			ExecutionTimeoutSecs: 5400,
		},
	}

	if len(provisionableLabels) == 0 {
		return []*swarming.SwarmingRpcsTaskSlice{s0}, nil
	}

	s1cmd := addProvisionArg(s0cmd, provisionableLabels)
	// Exclude provisionable label dimensions from the second slice's dimension set.
	s1Dims := s0Dims[:len(dimensions)]
	s1 := &swarming.SwarmingRpcsTaskSlice{
		// TODO(akeshet): Determine correct expiration time.
		ExpirationSecs:  30,
		WaitForCapacity: false,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Command:    s1cmd,
			Dimensions: s1Dims,
			// TODO(akeshet): Make execution timeout a commandline argument.
			ExecutionTimeoutSecs: 5400,
		},
	}

	return []*swarming.SwarmingRpcsTaskSlice{s0, s1}, nil
}

// skylabWorkerCommand returns a commandline slice for skylab_swarming_worker, as it should
// be run on a bot.
func skylabWorkerCommand(taskName string, clientTest bool, keyvalsJSON string, logdogURL string) []string {
	cmd := make([]string, 0, 10 /*TODO: correctly count the upper bound*/)
	cmd = append(cmd, "/opt/infra-tools/skylab_swarming_worker")
	cmd = append(cmd, "-task-name", taskName)
	if clientTest {
		cmd = append(cmd, "-client-test")
	}
	if keyvalsJSON != "" {
		cmd = append(cmd, "-keyvals", keyvalsJSON)
	}
	if logdogURL != "" {
		cmd = append(cmd, "-logdog-annotation-url", logdogURL)
	}
	return cmd
}

// addProvisionArg adds provision arguments to a skylab worker command, are returns them
// (as a separate slice with its own backing array).
func addProvisionArg(cmd []string, provisionableLabels []string) []string {
	newCmd := make([]string, 0, len(cmd)+2)
	newCmd = append(newCmd, cmd...)

	strippedLabels := make([]string, len(provisionableLabels))
	for i, l := range provisionableLabels {
		strippedLabels[i] = strings.TrimPrefix(l, "provisionable-")
	}

	newCmd = append(newCmd, "-provision-labels", strings.Join(strippedLabels, ","))
	return newCmd
}
