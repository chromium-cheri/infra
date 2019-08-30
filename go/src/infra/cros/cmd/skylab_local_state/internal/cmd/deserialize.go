// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_local_state"
)

// Deserialize subcommand: Gather DUT labels and attributes into a host info file.
func Deserialize(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "deserialize -request_json /path/to/request.json -input_json /path/to/input/proto.json -output_json /path/to/output.json",
		ShortDesc: "Read in host info proto and write it to a host info file.",
		LongDesc: `Read in host info proto and write it to a host info file.

Read a test_platform/skylab_local_state/host_info.proto JSON-pb and write it
to the host info store file inside the results directory.

Write provisionable labels and DUT hostname as a DeserializeResponse JSON-pb to
the file given by -output_json.
`,
		CommandRun: func() subcommands.CommandRun {
			c := &deserializeRun{}

			c.authFlags.Register(&c.Flags, authOpts)

			c.Flags.StringVar(&c.inputPath, "input_json", "", "Path to JSON AutotestHostInfo to read.")
			c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to JSON DeserializeResponse to write.")
			c.Flags.StringVar(&c.inputPath, "request_json", "", "Path to JSON DeserializeRequest to read.")
			return c
		},
	}
}

type deserializeRun struct {
	subcommands.CommandRunBase

	authFlags authcli.Flags

	inputPath   string
	outputPath  string
	requestPath string
}

func (c *deserializeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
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

func (c *deserializeRun) validateArgs() error {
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

func (c *deserializeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var request skylab_local_state.DeserializeRequest
	if err := readJSONPb(c.requestPath, &request); err != nil {
		return err
	}

	if err := validateDeserializeRequest(&request); err != nil {
		return err
	}

	var hostInfo skylab_local_state.AutotestHostInfo
	if err := readJSONPb(c.inputPath, &hostInfo); err != nil {
		return err
	}

	if err := writeHostInfo(request.ResultsDir, request.DutName, &hostInfo); err != nil {
		return err
	}

	response := skylab_local_state.DeserializeResponse{}

	return writeJSONPb(c.outputPath, &response)
}

func validateDeserializeRequest(request *skylab_local_state.DeserializeRequest) error {
	if request == nil {
		return fmt.Errorf("nil request")
	}

	var missingArgs []string

	if request.ResultsDir == "" {
		missingArgs = append(missingArgs, "results dir")
	}

	if request.DutName == "" {
		missingArgs = append(missingArgs, "DUT hostname")
	}

	if len(missingArgs) > 0 {
		return fmt.Errorf("no %s provided", strings.Join(missingArgs, ", "))
	}

	return nil
}
