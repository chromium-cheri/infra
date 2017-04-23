// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"os"

	"github.com/maruel/subcommands"

	"github.com/luci/luci-go/common/auth"
	"github.com/luci/luci-go/common/cli"
	"github.com/luci/luci-go/common/flag/stringmapflag"
	"github.com/luci/luci-go/common/logging"
)

func editCmd(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "edit [options]",
		ShortDesc: "Consumes a JobDescription on stdin, edits it, and emits it on stdout.",
		LongDesc: `Allows common manipulations to a JobDescription. Example:

		try-recipe builder-def ... |
			try-recipe edit -d os=Linux -p something="[100]" |
			try-recipe launch
		`,

		CommandRun: func() subcommands.CommandRun {
			ret := &cmdEdit{}
			ret.logCfg.Level = logging.Info

			ret.Flags.Var(&ret.dimensions, "d", "shorthand for 'dimension'")
			ret.Flags.Var(&ret.dimensions, "dimension",
				"override a dimension. Providing an empty value will remove that dimension.")

			ret.Flags.Var(&ret.properties, "p", "shorthand for 'property'")
			ret.Flags.Var(&ret.properties, "property",
				"override a recipe property. Providing an empty value will remove that property.")

			ret.Flags.Var(&ret.environment, "e", "shorthand for 'env'")
			ret.Flags.Var(&ret.environment, "env",
				"override an environment. Providing an empty value will remove that envvar.")
			return ret
		},
	}
}

type cmdEdit struct {
	subcommands.CommandRunBase

	logCfg logging.Config

	dimensions  stringmapflag.Value
	properties  stringmapflag.Value
	environment stringmapflag.Value
}

func (c *cmdEdit) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := c.logCfg.Set(cli.GetContext(a, c, env))

	jd := &JobDefinition{}
	if err := json.NewDecoder(os.Stdin).Decode(jd); err != nil {
		logging.Errorf(ctx, "fatal error: %s", err)
		return 1
	}

	jd, err := jd.Edit(c.dimensions, c.properties, c.environment)
	if err != nil {
		logging.Errorf(ctx, "fatal error: %s", err)
		return 1
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(jd); err != nil {
		logging.Errorf(ctx, "fatal error: %s", err)
		return 1
	}

	return 0
}
