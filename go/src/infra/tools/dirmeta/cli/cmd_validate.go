// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cli

import (
	"fmt"
	"infra/tools/dirmeta"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
)

func cmdValidate() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `validate [file1 [file2]]`,
		ShortDesc: "validate metadata files",
		LongDesc: text.Doc(`
			Validate metadata files.

			The positional arguments must be paths to the files.
			Each file should be in either DIR_METADATA format, or legacy OWNERS
			format.
		`),
		CommandRun: func() subcommands.CommandRun {
			r := &validateRun{}
			return r
		},
	}
}

type validateRun struct {
	baseCommandRun
}

func (r *validateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	exitCode := 0
	for _, fileName := range args {
		if err := dirmeta.ValidateFile(fileName); err != nil {
			fmt.Printf("%s: %s\n", fileName, err)
			exitCode = 1
		} else {
			fmt.Printf("%s: valid\n", fileName)
		}
	}
	return exitCode
}
