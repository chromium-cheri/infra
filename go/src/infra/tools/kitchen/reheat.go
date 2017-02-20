// Copyright 2016 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"golang.org/x/net/context"

	"infra/tools/kitchen/proto"

	"github.com/luci/luci-go/common/cli"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/flag/stringlistflag"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/system/exitcode"
)

// cmdReheat runs a recipe from local recipe 'bundle' (i.e. the output of
// a `recipes.py bundle` command.
var cmdReheat = &subcommands.Command{
	UsageLine: "reheat -recipe <recipe> [-bundle-path <path>]",
	ShortDesc: "bootstraps a LUCI job from a bundled recipe.",
	LongDesc:  "Bootstraps a LUCI job from a bundled recipe.",
	CommandRun: func() subcommands.CommandRun {
		var c reheatRun

		// Initialize our AnnotationFlags operational argument.
		c.rl.opArgs.AnnotationFlags = &recipe_engine.Arguments_AnnotationFlags{}

		fs := &c.Flags
		fs.StringVar(&c.rl.recipe, "recipe", "<recipe>", "Name of the recipe to run")
		fs.StringVar(&c.rl.bundlePath, "bundle-path", "bundle",
			"local path to the recipe bundle. You may obtain a recipe bundle by running "+
				"the `recipes.py bundle` subcommand from any recipe repo.")
		fs.Var(&c.PythonPaths, "python-path", "Python path to include. Can be specified multiple times.")
		fs.StringVar(
			&c.rl.workDir,
			"workdir",
			"",
			`The working directory for recipe execution. It must not exist or be empty. Defaults to "./kitchen-workdir."`)
		fs.StringVar(&c.Properties, "properties", "",
			"A JSON string containing the properties. Mutually exclusive with -properties-file.")
		fs.StringVar(&c.PropertiesFile, "properties-file", "",
			"A file containing a JSON string of properties. Mutually exclusive with -properties.")
		fs.StringVar(
			&c.rl.outputResultJSONFile,
			"output-result-json",
			"",
			"The file to write the JSON serialized returned value of the recipe to")
		fs.BoolVar(
			&c.rl.opArgs.AnnotationFlags.EmitTimestamp,
			"timestamps",
			false,
			"If true, print CURRENT_TIMESTAMP annotations.")
		fs.StringVar(
			&c.CacheDir,
			"cache-dir",
			"",
			"Directory with caches. If not empty, slashes will be converted to OS-native separators, "+
				"it will be made absolute and passed to the recipe.")
		fs.StringVar(
			&c.TempDir,
			"temp-dir",
			"",
			"Temporary directory. If not empty, slashes will be converted to OS-native separators, "+
				"it will be made absolute and passed to the recipe.")

		c.logdog.addFlags(fs)

		return &c
	},
}

type reheatRun struct {
	subcommands.CommandRunBase

	Properties     string
	PropertiesFile string
	PythonPaths    stringlistflag.Flag
	CacheDir       string
	TempDir        string

	rl     recipeLocalRun
	logdog cookLogDogParams
}

// normalizeFlags validates and normalizes flags.
func (c *reheatRun) normalizeFlags(env environ.Env) error {
	if err := c.rl.normalize(); err != nil {
		return err
	}

	if c.Properties != "" && c.PropertiesFile != "" {
		return fmt.Errorf("only one of -properties or -properties-file is allowed")
	}

	// If LogDog is enabled, all required LogDog flags must be supplied.
	if err := c.logdog.setupAndValidate(env); err != nil {
		return err
	}

	// Normalize c.PythonPaths
	for i, p := range c.PythonPaths {
		p := filepath.FromSlash(p)
		p, err := filepath.Abs(p)
		if err != nil {
			return fmt.Errorf("invalid python path %q: %s", p, err)
		}
		c.PythonPaths[i] = p
	}

	return nil
}

// execRecipe runs `recipes run` that executes the bundled recipe, and returns
// exit code.
func (c *reheatRun) execRecipe(ctx context.Context, tdir string) (recipeExitCode int, err error) {
	// Build our environment.
	env := environ.System()
	env.Set("PYTHONPATH", strings.Join(c.PythonPaths, string(os.PathListSeparator)))

	// Bootstrap through LogDog Butler?
	if c.logdog.active() {
		return c.logdog.runWithLogdogButler(ctx, &c.rl, tdir, env)
	}

	recipeCmd, err := c.rl.command(ctx, tdir, env)
	if err != nil {
		return 0, fmt.Errorf("failed to build recipe command: %s", err)
	}
	printCommand(recipeCmd)

	recipeCmd.Stdout = os.Stdout
	recipeCmd.Stderr = os.Stderr

	err = recipeCmd.Run()
	if rv, has := exitcode.Get(err); has {
		return rv, nil
	}
	return 0, fmt.Errorf("failed to run recipe: %s", err)
}

// pathModuleProperties returns properties for the "recipe_engine/path" module.
func (c *reheatRun) pathModuleProperties() (map[string]string, error) {
	paths := []struct{ name, path string }{
		{"cache_dir", c.CacheDir},
		{"temp_dir", c.TempDir},
	}
	props := make(map[string]string, len(paths))
	for _, p := range paths {
		if p.path == "" {
			continue
		}
		native := filepath.FromSlash(p.path)
		abs, err := filepath.Abs(native)
		if err != nil {
			return nil, fmt.Errorf("could not make dir %q absolute: %s", native, err)
		}
		props[p.name] = abs
	}

	return props, nil
}

func (c *reheatRun) Run(a subcommands.Application, args []string, env subcommands.Env) (exitCode int) {
	ctx := cli.GetContext(a, c, env)
	sysEnv := environ.System()

	// Process flags.
	if len(args) != 0 {
		fmt.Fprintf(os.Stderr, "unexpected arguments: %v", args)
		return 1
	}

	if err := c.normalizeFlags(sysEnv); err != nil {
		err = errors.Annotate(err).Reason("failed to normalize flags").Err()

		logAnnotatedErr(ctx, err)
		c.Flags.Usage()
		return 1
	}

	err := c.runErr(ctx, args)
	switch {
	case errors.Unwrap(err) == context.Canceled:
		log.Warningf(ctx, "Process was cancelled.")
	case err != nil:
		logAnnotatedErr(ctx, err)
	}
	return getReturnCode(err)
}

func (c *reheatRun) runErr(ctx context.Context, args []string) error {
	// Parse properties.
	props, err := parseProperties(c.Properties, c.PropertiesFile)
	if err != nil {
		return errors.Annotate(err).Reason("could not parse properties").Err()
	}

	// Let infra_path recipe module know that we are using swarmbucket paths.
	// Relevant code:
	// https://chromium.googlesource.com/chromium/tools/depot_tools/+/248331450c05c59c8e966c806f00bd2475e36603/recipe_modules/infra_paths/api.py#12
	// https://chromium.googlesource.com/chromium/tools/depot_tools/+/248331450c05c59c8e966c806f00bd2475e36603/recipe_modules/infra_paths/path_config.py#57
	if _, ok := props["path_config"]; ok {
		return errors.New(`"path_config" property must not be set; it is reserved by kitchen`)
	}
	if props == nil {
		props = map[string]interface{}{}
	}
	// Configure paths that the recipe will use.
	if pathProps, err := c.pathModuleProperties(); err != nil {
		return errors.Annotate(err).Err()
	} else if len(pathProps) > 0 {
		props["$recipe_engine/path"] = pathProps
	}

	// If we're not using LogDog, send out annotations.
	bootstapSuccess := true
	emitTimestamps := c.rl.opArgs.AnnotationFlags.EmitTimestamp
	if c.logdog.shouldEmitAnnotations() {
		if emitTimestamps {
			annotateTime(ctx)
		}
		annotate("SEED_STEP", BootstrapStepName)
		annotate("STEP_CURSOR", BootstrapStepName)
		if emitTimestamps {
			annotateTime(ctx)
		}
		annotate("STEP_STARTED")
		defer func() {
			annotate("STEP_CURSOR", BootstrapStepName)
			if emitTimestamps {
				annotateTime(ctx)
			}
			if bootstapSuccess {
				annotate("STEP_CLOSED")
			} else {
				annotate("STEP_EXCEPTION")
			}
			if emitTimestamps {
				annotateTime(ctx)
			}
		}()

		for k, v := range props {
			// Order is not stable, but that is okay.
			jv, err := json.Marshal(v)
			if err != nil {
				return errors.Annotate(err).Err()
			}
			annotate("SET_BUILD_PROPERTY", k, string(jv))
		}
	}
	c.rl.properties = props

	// Run the recipe.
	var recipeExitCode int
	err = withTempDir(ctx, func(ctx context.Context, tdir string) (err error) {
		recipeExitCode, err = c.execRecipe(ctx, tdir)
		return
	})
	if err != nil {
		bootstapSuccess = false
		return errors.Annotate(err).Err()
	}
	return returnCodeError(recipeExitCode)
}
