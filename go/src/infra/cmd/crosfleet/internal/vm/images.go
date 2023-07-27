// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"flag"
	"fmt"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmdsupport/cmdlib"
	"infra/libs/vmlab"

	vmapi "infra/libs/vmlab/api"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
)

const (
	// imagesCmdName is the name of the `crosfleet vm images` command.
	imagesCmdName = "images"
)

var images = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...]", imagesCmdName),
	ShortDesc: "list available VM images for leasing",
	LongDesc:  `list available VM images for leasing`,
	CommandRun: func() subcommands.CommandRun {
		c := &imagesRun{}
		c.imagesFlags.register(&c.Flags)
		return c
	},
}

type imagesRun struct {
	subcommands.CommandRunBase
	imagesFlags
	authFlags authcli.Flags
	envFlags  common.EnvFlags
	printer   common.CLIPrinter
}

func (c *imagesRun) Run(a subcommands.Application, _ []string, env subcommands.Env) int {
	if err := c.innerRun(a, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *imagesRun) innerRun(a subcommands.Application, env subcommands.Env) error {
	iapi, err := vmlab.NewImageApi(vmapi.ProviderId_CLOUDSDK)
	if err != nil {
		return err
	}

	if c.board == "" {
		c.board = "*"
	}

	images, err := iapi.ListImages(fmt.Sprintf("(labels.build-type:release AND labels.board:%s)", c.board))
	if err != nil {
		return err
	}

	c.printer.WriteTextStdout(fmt.Sprintf("%d available images:", len(images)))
	for _, image := range images {
		c.printer.WriteTextStdout(image.GetName())
	}
	return nil
}

// imagesFlags contains parameters for the "vm images" subcommand.
type imagesFlags struct {
	board string
}

// Registers images-specific flags.
func (c *imagesFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.board, "board", "", "Only list images for a specific board")
}
