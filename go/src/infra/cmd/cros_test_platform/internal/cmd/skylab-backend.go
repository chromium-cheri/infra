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

	"infra/cmd/cros_test_platform/internal/environment"
)

// SkylabBackend subcommand: Run a set of enumerated tests against skylab backend.
var SkylabBackend = &subcommands.Command{
	UsageLine: "skylab-backend",
	ShortDesc: "Run a set of enumerated tests against skylab backend.",
	LongDesc: `Run a set of enumerated tests against skylab backend.

	Placeholder only, not yet implemented.`,
	CommandRun: func() subcommands.CommandRun {
		c := &skylabBackendRun{}
		return c
	},
}

type skylabBackendRun struct {
	subcommands.CommandRunBase
}

func (c *skylabBackendRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *skylabBackendRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if !env[environment.SWARMING_SERVER].Exists {
		return fmt.Errorf("required env var %s not defined", environment.SWARMING_SERVER)
	}

	buf, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	request := &steps.BackendRequest{}
	if err := proto.Unmarshal(buf, request); err != nil {
		return errors.Annotate(err, "unmarshal BackendRequest").Err()
	}
	response, err := c.handleRequest(a.GetErr(), request)
	if err != nil {
		return err
	}
	outBuf, err := proto.Marshal(response)
	if err != nil {
		return errors.Annotate(err, "marshal BackendRequest").Err()
	}
	if _, err = a.GetOut().Write(outBuf); err != nil {
		return errors.Annotate(err, "writing response to stdout").Err()
	}
	return nil
}

func (c *skylabBackendRun) handleRequest(output io.Writer, req *steps.BackendRequest) (*steps.BackendResponse, error) {
	response := &steps.BackendResponse{}
	return response, nil
}
