// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"flag"
	"os"

	"github.com/maruel/subcommands"

	"github.com/luci/luci-go/common/cli"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/flag/stringlistflag"
	"github.com/luci/luci-go/common/flag/stringmapflag"
	"github.com/luci/luci-go/common/logging"
)

func editCmd() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "edit [options]",
		ShortDesc: "Consumes a JobDescription on stdin, edits it, and emits it on stdout.",
		LongDesc: `Allows common manipulations to a JobDescription. Example:

		try-recipe builder-def ... |
			try-recipe edit -d os=Linux -p something=[100] |
			try-recipe launch
		`,

		CommandRun: func() subcommands.CommandRun {
			ret := &cmdEdit{}
			ret.logCfg.Level = logging.Info

			ret.editFlags.register(&ret.Flags)

			return ret
		},
	}
}

type cmdEdit struct {
	subcommands.CommandRunBase

	logCfg logging.Config

	editFlags editFlags
}

type editFlags struct {
	recipeIsolate  string
	recipeURL      string
	recipeRevision string
	dimensions     stringmapflag.Value
	properties     stringmapflag.Value
	environment    stringmapflag.Value
	cipdPackages   stringmapflag.Value
	prefixPathEnv  stringlistflag.Flag
	recipeName     string

	swarmingServer string
}

func (e *editFlags) register(fs *flag.FlagSet) {
	fs.Var(&e.dimensions, "d", "shorthand for 'dimension'")
	fs.Var(&e.dimensions, "dimension",
		("override a dimension. This takes a parameter of dimension=value. " +
			"Providing an empty value will remove that dimension."))

	fs.Var(&e.properties, "p", "shorthand for 'property'")
	fs.Var(&e.properties, "property",
		("override a recipe property. This takes a parameter of property_name=json_value. " +
			"Providing an empty json_value will remove that property."))

	fs.Var(&e.environment, "e", "shorthand for 'env'")
	fs.Var(&e.environment, "env",
		("override an environment. This takes a parameter of env_var=value. " +
			"Providing an empty value will remove that envvar."))

	fs.Var(&e.cipdPackages, "cp", "shorthand for 'cipd-pkg'")
	fs.Var(&e.cipdPackages, "cipd-pkg",
		("override a cipd package. This takes a parameter of subdir:pkgname=version."))

	fs.Var(&e.prefixPathEnv, "ppe", "shorthand for 'prefix-path-env'")
	fs.Var(&e.prefixPathEnv, "prefix-path-env",
		"Add -prefix-path-env entries. Use a value of `!value` to remove a path entry.")

	fs.StringVar(&e.recipeIsolate, "rbh", "", "shorthand for 'recipe-bundle-hash'")
	fs.StringVar(&e.recipeIsolate, "recipe-bundle-hash", "", "override the recipe bundle hash. See also `recipe-isolate`.")

	fs.StringVar(&e.recipeURL, "ru", "", "shorthand for 'recipe-url'")
	fs.StringVar(&e.recipeURL, "recipe-url", "", "override the recipe repo (if not using a bundle).")

	fs.StringVar(&e.recipeRevision, "rr", "", "shorthand for 'recipe-revision'")
	fs.StringVar(&e.recipeRevision, "recipe-revision", "", "override the recipe repo revision (if not using a bundle).")

	fs.StringVar(&e.recipeName, "r", "", "shorthand for 'recipe'")
	fs.StringVar(&e.recipeName, "recipe", "", "override the recipe to run.")

	fs.StringVar(&e.swarmingServer, "S", "", "shorthand for 'swarm-server'")
	fs.StringVar(&e.swarmingServer, "swarm-server", "", "The swarming server to launch the task on.")
}

func (e *editFlags) Edit(jd *JobDefinition) (*JobDefinition, error) {
	ejd := jd.Edit()
	ejd.RecipeSource(e.recipeIsolate, e.recipeURL, e.recipeRevision)
	ejd.Recipe(e.recipeName)
	ejd.Dimensions(e.dimensions)
	ejd.Env(e.environment)
	ejd.Properties(e.properties)
	ejd.CipdPkgs(e.cipdPackages)
	ejd.SwarmingServer(e.swarmingServer)
	ejd.PrefixPathEnv(e.prefixPathEnv)
	return ejd.Finalize()
}

func editMode(cb func(jd *JobDefinition) (*JobDefinition, error)) error {
	jd := &JobDefinition{}
	if err := json.NewDecoder(os.Stdin).Decode(jd); err != nil {
		return errors.Annotate(err).Reason("decoding JobDefinition").Err()
	}

	jd, err := cb(jd)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(jd); err != nil {
		return errors.Annotate(err).Reason("encoding JobDefinition").Err()
	}

	return nil
}

func (c *cmdEdit) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := c.logCfg.Set(cli.GetContext(a, c, env))

	if err := editMode(c.editFlags.Edit); err != nil {
		logging.WithError(err).Errorf(ctx, "fatal")
		return 1
	}

	return 0
}
