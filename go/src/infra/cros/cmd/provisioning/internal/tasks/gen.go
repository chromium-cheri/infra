// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"log"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"

	"infra/cmdsupport/cmdlib"
)

// TODO(otabek@): Extend for interactive generate.

// Gen generates example of input structure.
var Gen = &subcommands.Command{
	UsageLine: "gen",
	ShortDesc: "Generate example of input file",
	LongDesc:  "Generate example of input file",
	CommandRun: func() subcommands.CommandRun {
		c := &genCmd{}
		return c
	},
}

type genCmd struct {
	subcommands.CommandRunBase
}

// Run executes the tool.
func (c *genCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *genCmd) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	in := &api.ProvisionInput{
		DutInputs: []*api.DUTInput{
			{
				Name: "Example DUT 1",
				SoftwareDependencies: []*api.DUTInput_SoftwareDependency{
					{
						Req: &api.DUTInput_SoftwareDependency_CrosOs{
							CrosOs: &api.InstallCrosRequest{
								CrosImagePath: &_go.StoragePath{
									HostType: _go.StoragePath_GS,
									Path:     "gs://chromeos-image-archive/board-release/R99-9999.99.99.0",
								},
								DlcSpecs:         []*api.InstallCrosRequest_DLCSpec{},
								PreserveStateful: false,
							},
						},
					},
					{
						Req: &api.DUTInput_SoftwareDependency_LacrosOs{
							LacrosOs: &api.InstallLacrosRequest{
								LacrosImagePath: &_go.StoragePath{
									HostType: _go.StoragePath_LOCAL,
									Path:     "/some/local/path/board-release/R99-9999.99.99.0",
								},
							},
						},
					},
				},
			},
		},
		NoReboot: false,
	}
	marshaler := jsonpb.Marshaler{
		Indent:       " ",
		EmitDefaults: false,
		EnumsAsInts:  false,
	}
	s, _ := marshaler.MarshalToString(in)
	log.Printf("\n%s\n", s)
	return nil
}
