// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"os"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/libs/skylab/swarming"
)

// SkylabExecute subcommand: Run a set of enumerated tests against skylab backend.
var SkylabExecute = &subcommands.Command{
	UsageLine: "skylab-execute",
	ShortDesc: "Run a set of enumerated tests against skylab backend.",
	LongDesc: `Run a set of enumerated tests against skylab backend.

	Placeholder only, not yet implemented.`,
	CommandRun: func() subcommands.CommandRun {
		c := &skylabExecuteRun{}
		return c
	},
}

type skylabExecuteRun struct {
	subcommands.CommandRunBase
}

func (c *skylabExecuteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *skylabExecuteRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	request, err := readBackendRequest(os.Stdin)
	if err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)

	// TODO(akeshet): Construct a working client based on environment arguments.
	client, err := swarming.New(ctx, nil, "")
	if err != nil {
		return err
	}

	response, err := c.handleRequest(ctx, a.GetErr(), request, client)
	if err != nil {
		return err
	}

	return writeBackendResponse(a.GetOut(), response)
}

func readBackendRequest(r io.Reader) (*steps.BackendRequest, error) {
	buf, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return nil, errors.Annotate(err, "unmarshal BackendRequest").Err()
	}

	request := &steps.BackendRequest{}
	if err := proto.Unmarshal(buf, request); err != nil {
		return nil, errors.Annotate(err, "unmarshal BackendRequest").Err()
	}

	return request, nil
}

func writeBackendResponse(w io.Writer, response *steps.BackendResponse) error {
	outBuf, err := proto.Marshal(response)
	if err != nil {
		return errors.Annotate(err, "marshal BackendResponse").Err()
	}

	if _, err = w.Write(outBuf); err != nil {
		return errors.Annotate(err, "marshal BackendResponse").Err()
	}

	return nil
}

func (c *skylabExecuteRun) handleRequest(ctx context.Context, output io.Writer, req *steps.BackendRequest, t *swarming.Client) (*steps.BackendResponse, error) {
	for _, test := range req.Enumeration.Tests {
		fmt.Fprintf(output, "would have emitted task for %s", test.Name)
	}
	response := &steps.BackendResponse{}
	return response, nil
}
