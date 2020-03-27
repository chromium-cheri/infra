// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cmdsupport/cmdlib"

	plan "go.chromium.org/chromiumos/infra/proto/go/test/plan/v1"
)

// TestPlan subcommand: Lint test plan.
var TestPlan = &subcommands.Command{
	UsageLine: "test-plan [FLAGS...] INPUT_FILE_GLOB [INPUT_FILE_GLOB...]",
	ShortDesc: "Lint Chrome OS test plan specification.",
	LongDesc: `Lint a (complete) specification of a Chrome OS test plan.

The test plan must be specified as a protobuf payload with schema defined at
https://chromium.googlesource.com/chromiumos/infra/proto/+/refs/heads/master/src/test/plan/v1/plan.proto

The lint includes some global uniqueness checks. Thus, validation may be
incomplete if a partial test plan is provided as input.

The test plan may be split over multiple files and directories, specified via
glob patterns as the positional arguments.`,
	CommandRun: func() subcommands.CommandRun {
		c := &testPlanRun{}
		c.Flags.BoolVar(
			&c.binaryFormat,
			"binary",
			false,
			`Decode input protobuf payload from the binary wire format.
By default, input is assumed to be encoded as JSON.`,
		)
		return c
	},
}

type testPlanRun struct {
	subcommands.CommandRunBase
	binaryFormat bool
}

type planFile struct {
	Path    string
	Payload plan.Plan
	errs    errors.MultiError
}

// Run implements the subcommands.CommandRun interface.
func (c *testPlanRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	ctx = logging.SetLevel(ctx, logging.Info)
	if err := c.innerRun(ctx, args); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *testPlanRun) innerRun(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.Reason("no input files").Err()
	}
	ps, err := c.load(ctx, args)
	if err != nil {
		return err
	}
	_ = ps
	return errors.Reason("not implemented").Err()
}

var unmarshaller = jsonpb.Unmarshaler{AllowUnknownFields: true}

func (c *testPlanRun) load(ctx context.Context, paths []string) ([]*planFile, error) {
	pfs := make([]*planFile, len(paths))
	for i, p := range paths {
		fs, err := filepath.Glob(p)
		if err != nil {
			return nil, errors.Annotate(err, "load").Err()
		}
		for _, f := range fs {
			pf := &planFile{}
			pfs[i] = pf
			if c.binaryFormat {
				s, err := ioutil.ReadFile(f)
				if err != nil {
					return nil, errors.Annotate(err, "load").Err()
				}
				proto.Unmarshal(s, &pf.Payload)
			} else {
				r, err := os.Open(f)
				if err != nil {
					return nil, errors.Annotate(err, "load").Err()
				}
				if err := unmarshaller.Unmarshal(r, &pf.Payload); err != nil {
					pf.errs = append(pf.errs, errors.Annotate(err, "load").Err())
				}
			}
		}
	}
	return pfs, nil
}
