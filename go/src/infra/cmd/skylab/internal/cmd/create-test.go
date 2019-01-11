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

	"infra/cmd/skylab/internal/site"
)

// CreateTest subcommand: create a test task.
var CreateTest = &subcommands.Command{
	UsageLine: "create-test TEST_NAME [FOO:BAR...]",
	ShortDesc: "Create a test task",
	LongDesc:  "Create a test task",
	CommandRun: func() subcommands.CommandRun {
		c := &createTestRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.client, "client-test", false, "Task is a client-side test")
		c.Flags.StringVar(&c.provisionable, "provision", "", "Comma-separated list of provisionable labels, in the form foo:bar")
		return c
	},
}

type createTestRun struct {
	subcommands.CommandRunBase
	authFlags     authcli.Flags
	envFlags      envFlags
	client        bool
	provisionable string
}

func (c *createTestRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *createTestRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.Flags.NArg() == 0 {
		return errors.New("not enough arguments, no test name specified")
	}

	taskName := c.Flags.Arg(0)
	userDimensions := c.Flags.Args()[1:]
	dimensions := make([]string, 2, 2+len(userDimensions))
	dimensions[0] = "pool:ChromeOSSkylab"
	dimensions[1] = "dut_state:ready"
	dimensions = append(dimensions, userDimensions...)

	provisionableLabels := strings.Split(c.provisionable, ",")

	e := c.envFlags.Env()

	logdogURL := generateLogLocation(e)
	// TODO(akeshet): get json from command line, or elsewhere.
	slices := getSlices(taskName, c.client, "", logdogURL, provisionableLabels, dimensions)

	req := &swarming.SwarmingRpcsNewTaskRequest{
		Name: taskName,
		// TODO(akeshet): Add appropriate tags.
		Tags:       nil,
		TaskSlices: slices,
		Priority:   1,
	}

	ctx := cli.GetContext(a, c, env)
	s, err := getSwarmingService(ctx, c.authFlags, c.envFlags)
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

func getSlices(taskName string, clientTest bool, keyvalsJSON string, logdogURL string, provisionableLabels []string,
	dimensions []string) []*swarming.SwarmingRpcsTaskSlice {
	s0cmd := skylabWorkerCommand(taskName, clientTest, keyvalsJSON, logdogURL)
	s0Dims := make([]*swarming.SwarmingRpcsStringPair, len(dimensions)+len(provisionableLabels))
	for i, dim := range dimensions {
		// TODO(akeshet): Handle malformed dimension (would have v="")
		k, v := strpair.Parse(dim)
		s0Dims[i] = &swarming.SwarmingRpcsStringPair{Key: k, Value: v}
	}
	for i, p := range provisionableLabels {
		// TODO(akeshet): Handle malformed dimension (would have v="")
		k, v := strpair.Parse(p)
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
		return []*swarming.SwarmingRpcsTaskSlice{s0}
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

	return []*swarming.SwarmingRpcsTaskSlice{s0, s1}
}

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
