// Copyright 2016 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/cli"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/flag/stringlistflag"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/system/exitcode"
	"github.com/luci/luci-go/common/system/filesystem"

	"infra/tools/kitchen/migration"
	"infra/tools/kitchen/third_party/recipe_engine"
	"infra/tools/kitchen/proto"
)

// BootstrapStepName is the name of kitchen's step where it makes preparations
// for running a recipe, e.g. fetches a repository.
const BootstrapStepName = "recipe bootstrap"

// Cook subcommand exit codes.
// cec = Cook Exit Code
const (
	// cecRecipeSuccess means recipe execution succeeded and there were no other
	// errors in kitchen.
	cecRecipeSuccess = iota
	// cecRecipeFailure means recipe execution failed and there were no other
	// errors in kitchen.
	cecRecipeFailure
	// cecRecipeInfraFailure means recipe execution infra-failed and there were
	// no other errors in kitchen.
	cecRecipeInfraFailure
	// cecUserError means arguments or other input was invalid.
	cecUserError
	// cecInternalError means a Kitchen-internal error happened. It may be
	// returned even if recipe succeeded.
	cecInternalError
	// cecCancelled means the whole kitchen execution was cancelled.
	// Typically returned on SIGTERM.
	cecCancelled
)

// cmdCook checks out a repository at a revision and runs a recipe.
var cmdCook = &subcommands.Command{
	UsageLine: "cook -repository <repository URL> -recipe <recipe>",
	ShortDesc: "bootstraps a LUCI job.",
	LongDesc:  "Bootstraps a LUCI job.",
	CommandRun: func() subcommands.CommandRun {
		var c cookRun

		// Initialize our AnnotationFlags operational argument.
		c.rr.opArgs.AnnotationFlags = &recipe_engine.Arguments_AnnotationFlags{}
		c.rr.opArgs.EngineFlags = &recipe_engine.Arguments_EngineFlags{}

		fs := &c.Flags
		fs.Var(&c.mode,
			"mode",
			"Build environment mode for Kitchen. Options are ["+cookModeFlagEnum.Choices()+"].")

		fs.StringVar(
			&c.RepositoryURL,
			"repository",
			"",
			"URL of a git repository with the recipe to run. Must have a recipe configuration at infra/config/recipes.cfg. "+
				"If unspecified will look for bundled recipes at -checkout-dir.")

		fs.StringVar(
			&c.Revision,
			"revision",
			"",
			"Revison of the recipe to run (if -repository is specified). It can be HEAD, a commit hash or a fully-qualified "+
				"ref. (defaults to HEAD)")

		fs.StringVar(
			&c.rr.recipeName,
			"recipe",
			"",
			"Name of the recipe to run")

		fs.Var(
			&c.PythonPaths,
			"python-path",
			"Python path to include. Can be specified multiple times.")

		fs.Var(
			&c.PrefixPathENV,
			"prefix-path-env",
			"Add this forward-slash-delimited filesystem path to the beginning of the PATH "+
				"environment. The path value will be made absolute relative to the current working directory. "+
				"Can be specified multiple times, in which case values will appear at the beginning "+
				"of PATH in the order that they are supplied.")

		fs.StringVar(
			&c.CheckoutDir,
			"checkout-dir",
			"kitchen-checkout",
			"The directory to check out the repository to or to look for bundled recipes. It must either: not exist, be empty, "+
				"be a valid Git repository, or be a recipe bundle.")

		fs.StringVar(
			&c.rr.workDir,
			"workdir",
			"kitchen-workdir",
			`The working directory for recipe execution. It must not exist or be empty. Defaults to "./kitchen-workdir."`)

		fs.StringVar(
			&c.Properties,
			"properties", "",
			"A JSON string containing the properties. Mutually exclusive with -properties-file.")

		fs.StringVar(
			&c.PropertiesFile,
			"properties-file", "",
			"A file containing a JSON string of properties. Mutually exclusive with -properties.")

		fs.StringVar(
			&c.OutputResultJSONPath,
			"output-result-json",
			"",
			"The file to write the result to as a JSONPB-formatted CookResult proto message")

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
			"Temporary directory to use. Forward slashes will be converted into OS-native separators.")

		c.logdog.addFlags(fs)

		return &c
	},
}

type cookRun struct {
	subcommands.CommandRunBase

	// For field documentation see the flags that these flags are bound to.

	RepositoryURL string
	Revision      string
	CheckoutDir   string

	Properties     string
	PropertiesFile string
	PythonPaths    stringlistflag.Flag
	PrefixPathENV  stringlistflag.Flag
	CacheDir       string
	TempDir        string

	OutputResultJSONPath string

	mode   cookModeFlag
	rr     recipeRun
	logdog cookLogDogParams
}

// normalizeFlags validates and normalizes flags.
func (c *cookRun) normalizeFlags(env environ.Env) error {
	if c.mode.cookMode == nil {
		return userError("missing mode (-mode)")
	}

	// Adjust some flags according to the chosen mode.
	if c.mode.onlyLogDog() {
		c.logdog.logDogOnly = true
	}

	if c.rr.workDir == "" {
		return userError("-workdir is required")
	}

	if c.RepositoryURL != "" && c.Revision == "" {
		c.Revision = "HEAD"
	} else if c.RepositoryURL == "" && c.Revision != "" {
		return userError("if -repository is unspecified -revision must also be unspecified.")
	}

	if c.RepositoryURL != "" && !validRevisionRe.MatchString(c.Revision) {
		return fmt.Errorf("invalid revision %q", c.Revision)
	}

	if c.CheckoutDir == "" {
		return fmt.Errorf("empty -checkout-dir")
	}

	if c.rr.recipeName == "" {
		return userError("-recipe is required")
	}

	if c.Properties != "" && c.PropertiesFile != "" {
		return userError("only one of -properties or -properties-file is allowed")
	}

	// If LogDog is enabled, all required LogDog flags must be supplied.
	if err := c.logdog.setupAndValidate(c.mode.cookMode, env); err != nil {
		return err
	}

	// normalizePathSlice normalizes a slice of forward-slash-delimited path
	// strings.
	//
	// This operation is destructive, as the normalized result uses the same
	// backing array as the initial path slice.
	normalizePathSlice := func(sp *stringlistflag.Flag) error {
		s := *sp
		seen := make(map[string]struct{}, len(s))
		normalized := s[:0]
		for _, p := range s {
			p := filepath.FromSlash(p)
			if err := filesystem.AbsPath(&p); err != nil {
				return err
			}
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			normalized = append(normalized, p)
		}

		*sp = normalized
		return nil
	}

	// Normalize c.PythonPaths
	if err := normalizePathSlice(&c.PythonPaths); err != nil {
		return err
	}

	// Normalize c.PrefixPathENV
	if err := normalizePathSlice(&c.PrefixPathENV); err != nil {
		return err
	}

	if c.TempDir != "" {
		c.TempDir = filepath.FromSlash(c.TempDir)
		if err := filesystem.AbsPath(&c.TempDir); err != nil {
			return err
		}
	}

	c.OutputResultJSONPath = filepath.FromSlash(c.OutputResultJSONPath)

	return nil
}

// ensureAndRun ensures that we have the recipe (according to -repository,
// -revision and -checkout-dir), and then run it.
func (c *cookRun) ensureAndRun(ctx context.Context, env environ.Env) (*kitchen.CookResult, error) {
	// Build both exported (env) PATH and local process PATH.
	if len(c.PrefixPathENV) > 0 {
		currentPATH, _ := env.Get("PATH")

		allPATH := make([]string, 0, len(c.PrefixPathENV)+1)
		allPATH = append(allPATH, c.PrefixPathENV...)
		if len(currentPATH) > 0 {
			allPATH = append(allPATH, currentPATH)
		}

		fullPATH := strings.Join(allPATH, string(os.PathListSeparator))
		env.Set("PATH", fullPATH)
		if err := os.Setenv("PATH", fullPATH); err != nil {
			return nil, errors.Annotate(err).Reason("failed to update process PATH").Err()
		}
	}

	result := &kitchen.CookResult{}
	if c.RepositoryURL == "" {
		// The ready-to-run recipe is already present on the file system.
		switch st, err := os.Stat(c.CheckoutDir); {
		case os.IsNotExist(err):
			return nil, userError("-repository not specified and -checkout-dir doesn't exist")
		case err != nil:
			return nil, errors.Annotate(err).Reason("could not stat -checkout-dir").Err()
		case !st.IsDir():
			return nil, userError("-checkout-dir is not a directory")
		}

		recipesPath, err := exec.LookPath(filepath.Join(c.CheckoutDir, "recipes"))
		if err != nil {
			return nil, errors.Annotate(err).Reason("could not find bundled recipes").Err()
		}
		c.rr.cmdPrefix = []string{recipesPath}
	} else {
		// Fetch the recipe.
		if err := checkoutRepository(ctx, c.CheckoutDir, c.RepositoryURL, c.Revision); err != nil {
			return nil, errors.Annotate(err).Reason("could not checkout %(repo)q at %(rev)q to %(path)q").
				D("repo", c.RepositoryURL).
				D("rev", c.Revision).
				D("path", c.CheckoutDir).
				Err()
		}
		// Read the path to the recipes.py within the fetched repo.
		recipesPath, err := getRecipesPath(c.CheckoutDir)
		if err != nil {
			return nil, errors.Annotate(err).Reason("could not read recipes.cfg").Err()
		}
		c.rr.cmdPrefix = []string{
			"python",
			filepath.Join(c.CheckoutDir, filepath.FromSlash(recipesPath), "recipes.py"),
		}
	}

	// Setup our working directory.
	var err error
	c.rr.workDir, err = prepareRecipeRunWorkDir(c.rr.workDir)
	if err != nil {
		return result, errors.Annotate(err).Reason("failed to prepare workdir").Err()
	}

	env.Set("PYTHONPATH", strings.Join(c.PythonPaths, string(os.PathListSeparator)))

	// Tell subprocesses to use Kitchen's temp dir.
	env.Set("TEMPDIR", c.TempDir)
	env.Set("TMPDIR", c.TempDir)
	env.Set("MAC_CHROMIUM_TMPDIR", c.TempDir)

	// Tell the recipe to write the result protobuf message to a file and read
	// it below.
	c.rr.opArgs.EngineFlags.UseResultProto = true
	c.rr.outputResultJSONFile = filepath.Join(c.TempDir, "recipe-result.json")

	rv := 0
	if c.logdog.active() {
		rv, result.Build, err = c.runWithLogdogButler(ctx, &c.rr, env)
		if err != nil {
			return nil, fmt.Errorf("failed to run recipe: %s", err)
		}
	} else {
		// This code is reachable only in buildbot mode.
		recipeCmd, err := c.rr.command(ctx, filepath.Join(c.TempDir, "rr"), env)
		if err != nil {
			return nil, fmt.Errorf("failed to build recipe command: %s", err)
		}
		printCommand(ctx, recipeCmd)

		recipeCmd.Stdout = os.Stdout
		recipeCmd.Stderr = os.Stderr

		err = recipeCmd.Run()
		var hasRV bool
		rv, hasRV = exitcode.Get(err)
		if !hasRV {
			return nil, errors.Annotate(err).Reason("failed to run recipe").Err()
		}
	}
	result.RecipeExitCode = &kitchen.OptionalInt32{Value: int32(rv)}

	// Now read the recipe result file.
	recipeResultFile, err := os.Open(c.rr.outputResultJSONFile)
	if err != nil {
		// The recipe result file must exist and be readable.
		// If it is not, it is a fatal error.
		return nil, errors.Annotate(err).Reason("could not read recipe result file at %(path)s").
			D("path", c.rr.outputResultJSONFile).
			Err()
	}
	defer recipeResultFile.Close()
	result.RecipeResult = &recipe_engine.Result{}
	if err := jsonpb.Unmarshal(recipeResultFile, result.RecipeResult); err != nil {
		return nil, errors.Annotate(err).Reason("could not parse recipe result").Err()
	}
	result.InfraSuccess = (result.RecipeResult.GetFailure() == nil ||
		// If the failure type is not step failure, it is an infra failure.
		result.RecipeResult.GetFailure().GetFailure() != nil)
	return result, nil
}

// pathModuleProperties returns properties for the "recipe_engine/path" module.
func (c *cookRun) pathModuleProperties() (map[string]string, error) {
	recipeTempDir := filepath.Join(c.TempDir, "rt")
	if err := ensureDir(recipeTempDir); err != nil {
		return nil, err
	}
	paths := []struct{ name, path string }{
		{"cache_dir", c.CacheDir},
		{"temp_dir", recipeTempDir},
	}

	props := make(map[string]string, len(paths))
	for _, p := range paths {
		if p.path == "" {
			continue
		}
		native := filepath.FromSlash(p.path)
		if err := filesystem.AbsPath(&native); err != nil {
			return nil, err
		}
		props[p.name] = native
	}

	return props, nil
}

// prepareProperties parses the properties specified by flags,
// validates them and add some extra properties to describe current build
// environment.
// May mutate some properties.
func (c *cookRun) prepareProperties(env environ.Env) (map[string]interface{}, error) {
	props, err := parseProperties(c.Properties, c.PropertiesFile)
	if err != nil {
		return nil, errors.Annotate(err).Reason("could not parse properties").Err()
	}
	if props == nil {
		props = map[string]interface{}{}
	}

	// Reject reserved properties.
	rejectProperties := []string{
		"$recipe_engine/path",
		"bot_id",
		// not specifying path_config means that all paths must be passed
		// explicitly. We do that below.
		"path_config",
	}
	for _, p := range rejectProperties {
		if _, ok := props[p]; ok {
			return nil, userError("%s property must not be set", p)
		}
	}

	// Configure paths that the recipe will use.
	pathProps, err := c.pathModuleProperties()
	if err != nil {
		return nil, err
	}
	props["$recipe_engine/path"] = pathProps

	// Use "generic" infra path config. See
	// https://chromium.googlesource.com/chromium/tools/depot_tools/+/master/recipes/recipe_modules/infra_paths/
	props["path_config"] = "generic"

	if err := c.mode.addProperties(props, env); err != nil {
		return nil, errors.Annotate(err).Reason("chosen mode could not add properties").Err()
	}
	if _, ok := props[PropertyBotId]; !ok {
		return nil, errors.Reason("chosen mode didn't add %(p)s property").
			D("p", PropertyBotId).
			Err()
	}

	err = migration.TransformProperties(props)
	if err != nil {
		return nil, err
	}

	return props, nil
}

func (c *cookRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	sysEnv := environ.System()

	// Process flags.
	if len(args) != 0 {
		fmt.Fprintf(os.Stderr, "unexpected arguments: %v", args)
		return cecUserError
	}
	if err := c.normalizeFlags(sysEnv); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		fmt.Fprintln(os.Stderr, "for usage run: kitchen cook -help")
		return cecUserError
	}

	result, err := c.runErr(ctx, args, sysEnv)
	uerr, isUserError := errors.Unwrap(err).(UserError)
	switch {
	case isUserError:
		fmt.Fprintln(os.Stderr, string(uerr))
		return cecUserError
	case errors.Unwrap(err) == context.Canceled:
		log.Warningf(ctx, "Process was cancelled.")
		return cecCancelled
	case err != nil:
		logAnnotatedErr(ctx, err)
		return cecInternalError
	case result.RecipeExitCode != nil && result.RecipeExitCode.Value == 0:
		return cecRecipeSuccess
	case result.InfraSuccess:
		return cecRecipeFailure
	default:
		return cecRecipeInfraFailure
	}
}

func (c *cookRun) runErr(ctx context.Context, args []string, env environ.Env) (*kitchen.CookResult, error) {
	// Write a result file right away in case kitchen crashes.
	if err := c.flushResult(&kitchen.CookResult{}); err != nil {
		return nil, err
	}

	// initialize temp dir.
	if c.TempDir == "" {
		tdir, err := ioutil.TempDir("", "kitchen")
		if err != nil {
			return nil, errors.Annotate(err).Reason("failed to create temporary directory").Err()
		}
		c.TempDir = tdir
		defer func() {
			if rmErr := os.RemoveAll(tdir); rmErr != nil {
				log.Warningf(ctx, "Failed to clean up temporary directory at [%s]: %s", tdir, rmErr)
			}
		}()
	}

	// Prepare recipe properties. Print them too.
	var err error
	if c.rr.properties, err = c.prepareProperties(env); err != nil {
		return nil, err
	}
	propsJSON, err := json.MarshalIndent(c.rr.properties, "", "  ")
	if err != nil {
		return nil, errors.Annotate(err).Reason("could not marshal properties to JSON").Err()
	}
	log.Infof(ctx, "using properties:\n%s", propsJSON)

	// If we're not using LogDog, send out annotations.
	bootstrapSuccess := false
	if c.logdog.shouldEmitAnnotations() {
		// This code is reachable only in buildbot mode.

		annotate := func(args ...string) {
			fmt.Printf("@@@%s@@@\n", strings.Join(args, "@"))
		}
		annotate("SEED_STEP", BootstrapStepName)
		annotate("STEP_CURSOR", BootstrapStepName)
		annotate("STEP_STARTED")
		defer func() {
			annotate("STEP_CURSOR", BootstrapStepName)
			if bootstrapSuccess {
				annotate("STEP_CLOSED")
			} else {
				annotate("STEP_EXCEPTION")
			}
		}()

		for k, v := range c.rr.properties {
			// Order is not stable, but that is okay.
			jv, err := json.Marshal(v)
			if err != nil {
				return nil, errors.Annotate(err).Err()
			}
			annotate("SET_BUILD_PROPERTY", k, string(jv))
		}
	}

	// Run the recipe.
	result, err := c.ensureAndRun(ctx, env)
	if err != nil {
		if result == nil {
			result = &kitchen.CookResult{}
		}
		result.InfraSuccess = false
		result.KitchenError = err.Error()
		if ferr := c.flushResult(result); ferr != nil {
			log.WithError(err).Errorf(ctx, "could not flush result")
		}
		return result, err
	}

	bootstrapSuccess = true
	return result, c.flushResult(result)
}

// flushResult writes the result to c.OutputResultJSOPath file
// if the path is specified.
func (c *cookRun) flushResult(result *kitchen.CookResult) (err error) {
	if c.OutputResultJSONPath == "" {
		return nil
	}

	defer func() {
		if err != nil {
			err = errors.Annotate(err).Reason("could not write result file at %(path)q").
				D("path", c.OutputResultJSONPath).
				Err()
		}
	}()

	f, err := os.Create(c.OutputResultJSONPath)
	if err != nil {
		return err
	}
	defer func() {
		err = f.Close()
		if err != nil {
			err = errors.Annotate(err).Reason("could not close file").Err()
		}
	}()
	m := jsonpb.Marshaler{EmitDefaults: true}
	return m.Marshal(f, result)
}

// unmarshalJSONWithNumber unmarshals JSON, where numbers are unmarshaled as
// json.Number.
func unmarshalJSONWithNumber(data []byte, dest interface{}) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode(dest)
}

func parseProperties(properties, propertiesFile string) (result map[string]interface{}, err error) {
	if properties != "" {
		err = unmarshalJSONWithNumber([]byte(properties), &result)
		if err != nil {
			err = userError("could not parse properties %s\n%s", properties, err)
		}
		return
	}
	if propertiesFile != "" {
		b, err := ioutil.ReadFile(propertiesFile)
		if err != nil {
			err = userError("could not read properties file %s\n%s", propertiesFile, err)
			return nil, err
		}
		err = unmarshalJSONWithNumber(b, &result)
		if err != nil {
			err = userError("could not parse JSON from file %s\n%s\n%s",
				propertiesFile, b, err)
		}
	}
	return
}

// printCommand prints cmd description to stdout and that it will be ran.
// panics if cannot read current directory or cannot make a command's current
// directory absolute.
func printCommand(ctx context.Context, cmd *exec.Cmd) {
	log.Infof(ctx, "running %q", cmd.Args)
	log.Infof(ctx, "command path: %s", cmd.Path)

	cd := cmd.Dir
	if cd == "" {
		var err error
		cd, err = os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not read working directory: %s\n", err)
			cd = ""
		}
	}
	if cd != "" {
		abs, err := filepath.Abs(cd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not make path %q absolute: %s\n", cd, err)
		} else {
			log.Infof(ctx, "current directory: %s", abs)
		}
	}

	log.Infof(ctx, "env:\n%s", strings.Join(cmd.Env, "\n"))
}
