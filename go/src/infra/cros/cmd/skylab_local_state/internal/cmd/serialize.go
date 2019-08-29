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
	"go.chromium.org/luci/common/cli"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_local_state"
)

// Serialize subcommand: Gather DUT labels and attributes into a host info file.
func Serialize(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "serialize -input_json /path/to/input.json -output_json /path/to/output.json",
		ShortDesc: "Gather DUT labels and attributes into a serialized host info proto.",
		LongDesc: `Gather DUT labels and attributes into serialized a host info proto.

Get static labels and attributes from the inventory service and provisionable
labels and attributes from the local bot state cache file.

Write all labels and attributes as a
test_platform/skylab_local_state/host_info.proto JSON-pb to the file given by -output_json.
`,
		CommandRun: func() subcommands.CommandRun {
			c := &serializeRun{}

			c.authFlags.Register(&c.Flags, authOpts)

			c.Flags.StringVar(&c.inputPath, "input_json", "", "Path to JSON SerializeRequest to read.")
			c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to JSON SerializeResponse to write.")
			return c
		},
	}
}

type serializeRun struct {
	subcommands.CommandRunBase

	authFlags authcli.Flags

	inputPath  string
	outputPath string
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

	return nil
}

func (c *serializeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var request skylab_local_state.SerializeRequest
	if err := readJSONPb(c.inputPath, &request); err != nil {
		return err
	}

	if err := validateSerializeRequest(&request); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)

	client, err := newInventoryClient(ctx, request.Config.AdminService, &c.authFlags)
	if err != nil {
		return err
	}

	dut, err := getDutInfo(ctx, client, request.DutName)
	if err != nil {
		return err
	}

	dutID := dut.GetCommon().GetId()
	if dutID == "" {
		return fmt.Errorf("No DUT ID for %s", request.DutName)
	}

	dutState, err := getDutState(request.Config.AutotestDir, dutID)
	if err != nil {
		return err
	}

	hostInfo := getFullHostInfo(dut, dutState)

	return writeJSONPb(c.outputPath, hostInfo)
}

func validateSerializeRequest(request *skylab_local_state.SerializeRequest) error {
	if request == nil {
		return fmt.Errorf("nil request")
	}

	var missingArgs []string

	if request.Config.GetAdminService() == "" {
		missingArgs = append(missingArgs, "admin service")
	}

	if request.Config.GetAutotestDir() == "" {
		missingArgs = append(missingArgs, "autotest dir")
	}

	if request.DutName == "" {
		missingArgs = append(missingArgs, "DUT hostname")
	}

	if len(missingArgs) > 0 {
		return fmt.Errorf("no %s provided", strings.Join(missingArgs, ", "))
	}

	return nil
}
