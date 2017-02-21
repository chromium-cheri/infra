package main

import (
	"os/exec"
	"path/filepath"
	"runtime"

	"golang.org/x/net/context"

	"infra/tools/kitchen/proto"

	"github.com/luci/luci-go/common/errors"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/system/environ"
)

// recipeLocalRun contains the arguments and logic necessary to run a recipe
// from a `bundled` recipe that exists locally on the filesystem.
type recipeLocalRun struct {
	bundlePath string

	recipe               string
	workDir              string
	outputResultJSONFile string

	properties map[string]interface{}
	opArgs     recipe_engine.Arguments
}

func (rl *recipeLocalRun) normalize() error {
	if rl.recipe == "" {
		return errors.New("-recipe is required")
	}

	if rl.bundlePath == "" {
		return errors.New("-bundle-path is required")
	}

	return nil
}

func (rl *recipeLocalRun) getMutableApguments() *recipe_engine.Arguments {
	return &rl.opArgs
}

func (rl *recipeLocalRun) command(ctx context.Context, tdir string, env environ.Env) (*exec.Cmd, error) {
	// Pass properties in a file.
	propertiesPath := filepath.Join(tdir, "properties.json")
	if err := encodeJSONToPath(propertiesPath, rl.properties); err != nil {
		return nil, errors.Annotate(err).Reason("could not write properties file at %(path)").
			D("path", propertiesPath).
			Err()
	}

	// Write our operational arguments.
	log.Debugf(ctx, "Using operational args: %s", rl.opArgs.String())
	opArgsPath := filepath.Join(tdir, "op_args.json")
	if err := encodeJSONToPath(opArgsPath, &rl.opArgs); err != nil {
		return nil, errors.Annotate(err).Reason("could not write arguments file at %(path)").
			D("path", opArgsPath).
			Err()
	}

	// Build our command (arguments first).
	runner := "recipes"
	if runtime.GOOS == "windows" {
		runner = "recipes.bat"
	}
	recipeCmd := exec.CommandContext(
		ctx,
		filepath.Join(rl.bundlePath, runner),
	)

	// Now add the arguments for the recipes.py that will be fetched.
	recipeCmd.Args = append(recipeCmd.Args,
		"--operational-args-path", opArgsPath,
		"run",
		"--properties-file", propertiesPath,
		"--workdir", rl.workDir,
	)
	if rl.outputResultJSONFile != "" {
		recipeCmd.Args = append(recipeCmd.Args,
			"--output-result-json", rl.outputResultJSONFile)
	}
	recipeCmd.Args = append(recipeCmd.Args, rl.recipe)

	// Apply our enviornment.
	if env.Len() > 0 {
		recipeCmd.Env = env.Sorted()
	}

	return recipeCmd, nil
}
