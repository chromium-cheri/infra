// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"infra/cmd/cros_test_platform/internal/summary"

	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/cli"
)

// Summarize subcommand: Summarize the execution in a form easy to display in
// LUCI
var Summarize = &subcommands.Command{
	UsageLine: "summarize -input_json /path/to/input.json -output_json /path/to/output.json",
	ShortDesc: "Digests execution response into recipe summary steps.",
	LongDesc:  `Digests execution response into recipe summary steps.`,
	CommandRun: func() subcommands.CommandRun {
		c := &summarizeRun{}
		c.addFlags()
		return c
	},
}

type summarizeRun struct {
	commonExecuteRun
}

func (c *summarizeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return exitCode(err)
	}

	err := c.innerRun(a, args, env)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
	}
	return exitCode(err)
}

func (c *summarizeRun) validateArgs() error {
	if c.inputPath == "" {
		return fmt.Errorf("-input_json not specified")
	}

	if c.outputPath == "" {
		return fmt.Errorf("-output_json not specified")
	}

	return nil
}

func (c *summarizeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = setupLogging(ctx)

	requests, err := c.readRequests()
	if err != nil {
		return err
	}
	responses, err := summary.For(requests)
	if err != nil {
		return err
	}
	return writeResponse(c.outputPath, responses)
}

func (c *summarizeRun) readRequests() (*steps.SummarizeRequests, error) {
	var rs steps.SummarizeRequests
	err := readRequest(c.inputPath, &rs)
	return &rs, err
}
