// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_local_state"
)

// Serialize subcommand: Gather host info file and wrap it with DUT name.
func Serialize(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "serialize -request_json /path/to/request.json -input_json /path/to/input/proto.json -output_json /path/to/output.json",
		ShortDesc: "Gather host info file and wrap it with DUT name for serialization.",
		LongDesc: `Gather host info file and wrap it with DUT name for serialization.

Get host info from the file given by -input_json and DUT identifier from the request.

Write it as a test_platform/skylab_local_state/multihost.proto JSON-pb to the file given by -output_json.
`,
		CommandRun: func() subcommands.CommandRun {
			c := &serializeRun{}

			c.authFlags.Register(&c.Flags, authOpts)

			c.Flags.StringVar(&c.inputPath, "input_json", "", "Path to JSON AutotestHostInfo to read.")
			c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to JSON MultiBotHostInfo to write.")
			c.Flags.StringVar(&c.inputPath, "request_json", "", "Path to JSON SerializeRequest to read.")
			return c
		},
	}
}

type serializeRun struct {
	subcommands.CommandRunBase

	authFlags authcli.Flags

	inputPath   string
	outputPath  string
	requestPath string
}

func (c *serializeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}

	err := c.innerRun(a, args, env)
	if err != nil {
		fmt.Fprintf(a.GetErr(), err.Error())
		return 1
	}
	return 0
}

func (c *serializeRun) validateArgs() error {
	if c.inputPath == "" {
		return fmt.Errorf("-input_json not specified")
	}

	if c.outputPath == "" {
		return fmt.Errorf("-output_json not specified")
	}

	if c.requestPath == "" {
		return fmt.Errorf("-request_json not specified")
	}

	return nil
}

func (c *serializeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var request skylab_local_state.SerializeRequest
	if err := readJSONPb(c.requestPath, &request); err != nil {
		return err
	}

	if err := validateSerializeRequest(&request); err != nil {
		return err
	}

	var hostInfo skylab_local_state.AutotestHostInfo
	if err := readJSONPb(c.inputPath, &hostInfo); err != nil {
		return err
	}

	message := skylab_local_state.MultiBotHostInfo{
		host_info: hostInfo,
		dut_name:  request.DutName,
	}

	return writeJSONPb(c.outputPath, message)
}

func validateSerializeRequest(request *skylab_local_state.SerializeRequest) error {
	if request == nil {
		return fmt.Errorf("nil request")
	}

	if request.DutName == "" {
		return fmt.Errorf("missing DUT hostname")
	}

	return nil
}
