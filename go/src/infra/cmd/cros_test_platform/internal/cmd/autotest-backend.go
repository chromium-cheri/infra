// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/tasker"
)

// AutotestBackend subcommand: Run a set of enumerated tests against skylab backend.
var AutotestBackend = &subcommands.Command{
	UsageLine: "autotest-backend",
	ShortDesc: "Run a set of enumerated tests against autotest backend.",
	LongDesc: `Run a set of enumerated tests against autotest backend.

	Placeholder only, not yet implemented.`,
	CommandRun: func() subcommands.CommandRun {
		c := &autotestBackendRun{}
		return c
	},
}

type autotestBackendRun struct {
	subcommands.CommandRunBase
}

func (c *autotestBackendRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *autotestBackendRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	buf, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return err
	}

	request := &steps.BackendRequest{}
	if err := proto.Unmarshal(buf, request); err != nil {
		return errors.Annotate(err, "unmarshal BackendRequest").Err()
	}

	if request.Environment == nil {
		return fmt.Errorf("request.Environment was nil")
	}
	if request.Environment.Autotest == nil {
		return fmt.Errorf("request.Environment.Autotest was nil")
	}

	return nil
}

func (c *autotestBackendRun) handleRequest(output io.Writer, req *steps.BackendRequest, t *tasker.Client) (*steps.BackendResponse, error) {
	for _, test := range req.Enumeration.Tests {
		fmt.Fprintf(output, "would have emitted task for %s", test.Name)
	}
	response := &steps.BackendResponse{}
	return response, nil
}
