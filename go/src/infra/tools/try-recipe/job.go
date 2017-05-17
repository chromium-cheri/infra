// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"net/url"
	"strings"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/client/archiver"
	swarming "github.com/luci/luci-go/common/api/swarming/swarming/v1"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/isolated"
	logdog_types "github.com/luci/luci-go/logdog/common/types"
)

const recipePropertiesJSON = "$RECIPE_PROPERTIES_JSON"
const recipeName = "$RECIPE_NAME"
const recipeCheckoutDir = "recipe-checkout-dir"

// RecipeIsolatedSource instructs the JobDefinition to obtain its recipe from an
// isolated recipe bundle.
type RecipeIsolatedSource struct {
	Isolated string `json:"isolated"`
}

// AddToTask adjusts the swarming task to include the isolated recipe source.
func (r *RecipeIsolatedSource) AddToTask(tsk *swarming.SwarmingRpcsNewTaskRequest) {
	if r == nil {
		return
	}
	tsk.Properties.Command = append(tsk.Properties.Command,
		"-checkout-dir", recipeCheckoutDir,
	)
	tsk.Properties.InputsRef.Isolated = string(r.Isolated)
}

// RecipeProdSource instructs the JobDefinition to obtain its recipes from
// a production (i.e. published in a repo) location.
type RecipeProdSource struct {
	Repo     string `json:"repo"`
	Revision string `json:"revision"`
}

// AddToTask adjusts the swarming task to include the isolated recipe source.
func (r *RecipeProdSource) AddToTask(tsk *swarming.SwarmingRpcsNewTaskRequest) {
	if r == nil {
		return
	}
	tsk.Properties.Command = append(tsk.Properties.Command,
		"-repository", r.Repo,
		"-revision", r.Revision,
	)
}

// Userland is the data in a swarmbucket task which is kitchen "down". All
// information here can be modified with the `edit` subcommand, and can be
// changed in production by changing the builder definitions.
type Userland struct {
	// Only one source may be defined at a time.
	RecipeIsolatedSource *RecipeIsolatedSource `json:"recipe_isolated_source"`
	RecipeProdSource     *RecipeProdSource     `json:"recipe_prod_source"`

	RecipeName       string                 `json:"recipe_name"`
	RecipeProperties map[string]interface{} `json:"recipe_properties"`

	Dimensions map[string]string `json:"dimensions"`
}

// Systemland is the data in a swarmbucket task which is kitchen "up". All
// information here can be modified with the `edit-system` subcommand, and can
// be changed in production by altering the implementation details of
// swarmbucket and/or the particular swarmbucket deployments.
type Systemland struct {
	// This env is the one that swarming gives to kitchen. If we need
	// a userspace-env we should add the relevent options to Kitchen so it can
	// present a modified environment to the task, but not be influced by it
	// directly.
	Env            map[string]string `json:"env"`
	PrefixPathEnvs []string          `json:"prefix_path_envs"`

	CipdPkgs map[string]map[string]string `json:"cipd_packages"`

	SwarmingTask *swarming.SwarmingRpcsNewTaskRequest `json:"swarming_task"`
}

// JobDefinition defines a 'try-recipe' job. It's like a normal Swarming
// NewTaskRequest, but with some recipe-specific extras.
//
// In particular, the RecipeIsolatedHash will be combined with the task's
// isolated (if any), by uploading a new isolated which 'includes' both.
//
// Additionally, RecipeProperties will replace any args in the swarming task's
// command which are the string $RECIPE_PROPERTIES_JSON.
type JobDefinition struct {
	SwarmingServer string `json:"swarming_server"`

	U *Userland   `json:"userland"`
	S *Systemland `json:"systemland"`
}

// JobDefinitionFromNewTaskRequest generates a new JobDefinition by parsing the
// given SwarmingRpcsNewTaskRequest. It expects that the
// SwarmingRpcsNewTaskRequest is for a swarmbucket-originating job (or at least
// looks like one :)).
func JobDefinitionFromNewTaskRequest(r *swarming.SwarmingRpcsNewTaskRequest) (*JobDefinition, error) {
	ret := &JobDefinition{
		S: &Systemland{SwarmingTask: r},
		U: &Userland{},
	}

	ingestMap := func(pairs *[]*swarming.SwarmingRpcsStringPair) map[string]string {
		ret := make(map[string]string, len(*pairs))
		for _, p := range *pairs {
			ret[p.Key] = p.Value
		}
		*pairs = nil
		return ret
	}
	ret.S.Env = ingestMap(&r.Properties.Env)
	ret.U.Dimensions = ingestMap(&r.Properties.Dimensions)

	ret.S.CipdPkgs = map[string]map[string]string{}
	for _, pkg := range r.Properties.CipdInput.Packages {
		if _, ok := ret.S.CipdPkgs[pkg.Path]; !ok {
			ret.S.CipdPkgs[pkg.Path] = map[string]string{}
		}
		ret.S.CipdPkgs[pkg.Path][pkg.PackageName] = pkg.Version
	}
	r.Properties.CipdInput.Packages = nil

	// This function removes a flag when used in the toProcess map below.
	deleteFn := func(value string) ([]string, error) { return nil, nil }

	// to be popoulated by -logdog-annotation-url
	logdogLocation := ""

	// This is a map of flag to a processing function.
	//
	// The processing function recieves the flag's 'value', and is expected to
	// return the replacement for the flag+value. Returning a nil replacement will
	// delete the flag from the command line, entirely.
	toProcess := map[string]func(value string) (replace []string, err error){
		"-properties": func(value string) ([]string, error) {
			ret.U.RecipeProperties = map[string]interface{}{}
			if err := json.NewDecoder(strings.NewReader(value)).Decode(&ret.U.RecipeProperties); err != nil {
				return nil, errors.Annotate(err).Reason("decoding -properties JSON").Err()
			}
			return []string{"-properties", recipePropertiesJSON}, nil
		},

		"-recipe": func(value string) ([]string, error) {
			ret.U.RecipeName = value
			return []string{"-recipe", recipeName}, nil
		},

		// we need to remove this so that it doesn't conflict with the replacement
		// in -repository.
		"-checkout-dir": deleteFn,

		"-repository": func(value string) ([]string, error) {
			if ret.U.RecipeProdSource == nil {
				ret.U.RecipeProdSource = &RecipeProdSource{}
			}
			ret.U.RecipeProdSource.Repo = value
			return nil, nil
		},

		"-revision": func(value string) ([]string, error) {
			if ret.U.RecipeProdSource == nil {
				ret.U.RecipeProdSource = &RecipeProdSource{}
			}
			ret.U.RecipeProdSource.Revision = value
			return nil, nil
		},

		"-prefix-path-env": func(value string) ([]string, error) {
			ret.S.PrefixPathEnvs = append(ret.S.PrefixPathEnvs, value)
			return nil, nil
		},

		"-logdog-annotation-url": func(value string) ([]string, error) {
			parsed, err := logdog_types.ParseURL(value)
			if err != nil {
				return nil, err
			}

			prefix, name := parsed.Path.Split()
			prefix = "swarm/${swarming_hostname}/${swarming_run_id}"
			parsed.Path = prefix.Join(name)

			// unfortunately, the logdog prefix stuff is smart and URL escapes shit :D
			value = strings.NewReplacer("%7B", "{", "%7D", "}").Replace(parsed.String())
			logdogLocation = value
			return []string{"-logdog-annotation-url", value}, nil
		},
	}

	newCmd := make([]string, 0, len(r.Properties.Command))

	skip := false
	for i, arg := range r.Properties.Command {
		if skip {
			skip = false
			continue
		}
		if fn, ok := toProcess[arg]; !ok {
			newCmd = append(newCmd, arg)
		} else {
			if strings.Contains(arg, "=") {
				toks := strings.SplitN(arg, "=", 2)
				replace, err := fn(toks[1])
				if err != nil {
					return nil, err
				}
				newCmd = append(newCmd, replace...)
			} else {
				if i+1 >= len(r.Properties.Command) {
					return nil, errors.
						Reason("%(arg)s in task definition, but no flag value found").
						D("arg", arg).
						Err()
				}
				replace, err := fn(r.Properties.Command[i+1])
				if err != nil {
					return nil, err
				}
				skip = true
				newCmd = append(newCmd, replace...)
			}
		}
	}

	ret.S.SwarmingTask.Properties.Command = newCmd

	if logdogLocation != "" {
		newTags := make([]string, len(r.Tags))
		copy(newTags, r.Tags)

		for i, t := range newTags {
			if strings.HasPrefix(t, "log_location:") {
				newTags[i] = "log_location:" + logdogLocation
			}
		}
		ret.S.SwarmingTask.Tags = newTags
	}

	ret.S.SwarmingTask.Properties.Command = newCmd

	if logdogLocation != "" {
		newTags := make([]string, len(r.Tags))
		copy(newTags, r.Tags)

		for i, t := range newTags {
			if strings.HasPrefix(t, "log_location:") {
				newTags[i] = "log_location:" + logdogLocation
			}
		}
		ret.S.SwarmingTask.Tags = newTags
	}

	return ret, nil
}

func updateMap(updates, orig map[string]string) {
	if len(updates) == 0 {
		return
	}

	for k, v := range updates {
		if v == "" {
			delete(orig, k)
		} else {
			orig[k] = v
		}
	}
}

// EditJobDefinition is a temporary type returned by JobDefinition.Edit. It
// holds a mutable JobDefinition and an error, allowing a series of Edit
// commands to be called while buffering the error (if any). Obtain the modified
// JobDefinition (or error) by calling Finalize.
type EditJobDefinition struct {
	jd  JobDefinition
	err error
}

// Edit returns a mutator wrapper which knows how to manipulate various aspects
// of the JobDefinition.
func (jd *JobDefinition) Edit() *EditJobDefinition {
	return &EditJobDefinition{*jd, nil}
}

// Finalize returns the mutated JobDefinition and/or error.
func (ejd *EditJobDefinition) Finalize() (*JobDefinition, error) {
	if ejd.err != nil {
		return nil, ejd.err
	}
	return &ejd.jd, nil
}

func (ejd *EditJobDefinition) tweak(fn func(*EditJobDefinition) error) {
	if ejd.err == nil {
		fn(ejd)
	}
}

// Recipe modifies the recipe to run. This must be resolvable in the current
// recipe source.
func (ejd *EditJobDefinition) Recipe(recipe string) {
	if recipe == "" {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		ejd.jd.U.RecipeName = recipe
		return nil
	})
}

// RecipeSource modifies the source for the recipes. This can either be an
// isolated hash (i.e. bundled recipes) or it can be a repo/revision pair (i.e.
// production or gerrit CL recipes).
func (ejd *EditJobDefinition) RecipeSource(isolated, repo, revision string) {
	if isolated == "" && repo == "" && revision == "" {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		if isolated != "" && (repo != "" || revision != "") {
			return errors.New("specify either isolated or (repo||revision), but not both")
		}
		if isolated != "" {
			ejd.jd.U.RecipeProdSource = nil
			ejd.jd.U.RecipeIsolatedSource = &RecipeIsolatedSource{isolated}
		} else {
			ejd.jd.U.RecipeIsolatedSource = nil
			if ejd.jd.U.RecipeProdSource == nil {
				ejd.jd.U.RecipeProdSource = &RecipeProdSource{}
			}
			if repo != "" {
				ejd.jd.U.RecipeProdSource.Repo = repo
			}
			if revision != "" {
				ejd.jd.U.RecipeProdSource.Revision = revision
			}
		}
		return nil
	})
}

// Dimensions edits the swarming definitions.
func (ejd *EditJobDefinition) Dimensions(dims map[string]string) {
	if len(dims) == 0 {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		if ejd.jd.U.Dimensions == nil {
			ejd.jd.U.Dimensions = dims
			return nil
		}
		updateMap(dims, ejd.jd.U.Dimensions)
		return nil
	})
}

// Env edits the swarming definitions.
func (ejd *EditJobDefinition) Env(env map[string]string) {
	if len(env) == 0 {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		if ejd.jd.S.Env == nil {
			ejd.jd.S.Env = env
			return nil
		}
		updateMap(env, ejd.jd.S.Env)
		return nil
	})
}

// Properties edits the recipe properties.
func (ejd *EditJobDefinition) Properties(props map[string]string) {
	if len(props) == 0 {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		for k, v := range props {
			if v == "" {
				delete(ejd.jd.U.RecipeProperties, v)
			} else {
				var obj interface{}
				if err := json.NewDecoder(strings.NewReader(v)).Decode(&obj); err != nil {
					return err
				}
				ejd.jd.U.RecipeProperties[k] = obj
			}
		}
		return nil
	})
}

// CipdPkgs allows you to edit the cipd packages. The mapping is in the form of:
//    subdir:name/of/package -> version
// If version is empty, this package will be removed (if it's present).
func (ejd *EditJobDefinition) CipdPkgs(cipdPkgs map[string]string) {
	if len(cipdPkgs) == 0 {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		for subdirPkg, vers := range cipdPkgs {
			subdir := "."
			pkg := subdirPkg
			if toks := strings.SplitN(subdirPkg, ":", 2); len(toks) > 1 {
				subdir, pkg = toks[0], toks[1]
			}
			if vers == "" {
				if _, ok := ejd.jd.S.CipdPkgs[subdir]; ok {
					delete(ejd.jd.S.CipdPkgs[subdir], pkg)
				}
			} else {
				if _, ok := ejd.jd.S.CipdPkgs[subdir]; !ok {
					ejd.jd.S.CipdPkgs[subdir] = map[string]string{}
				}
				ejd.jd.S.CipdPkgs[subdir][pkg] = vers
			}
		}
		return nil
	})
}

// SwarmingServer allows you to modify the current SwarmingServer used by this
// try-recipe pipeline. Note that the isolated server is derived from this, so
// if you're editing this value, do so before passing the JobDefinition through
// the `isolate` subcommand.
func (ejd *EditJobDefinition) SwarmingServer(host string) {
	if host == "" {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		ejd.jd.SwarmingServer = host
		return nil
	})
}

// PrefixPathEnv controls kitchen's -prefix-path-env commandline variables.
// Values prepended with '!' will remove them from the existing list of values
// (if present). Otherwise these values will be appended to the current list of
// path-prefix-envs.
func (ejd *EditJobDefinition) PrefixPathEnv(values []string) {
	if len(values) == 0 {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		for _, v := range values {
			if strings.HasPrefix(v, "!") {
				var toCut []int
				for i, cur := range ejd.jd.S.PrefixPathEnvs {
					if cur == v[1:] {
						toCut = append(toCut, i)
					}
				}
				for _, i := range toCut {
					ejd.jd.S.PrefixPathEnvs = append(
						ejd.jd.S.PrefixPathEnvs[:i],
						ejd.jd.S.PrefixPathEnvs[i+1:]...)
				}
			} else {
				ejd.jd.S.PrefixPathEnvs = append(ejd.jd.S.PrefixPathEnvs, v)
			}
		}
		return nil
	})
}

// GetSwarmingNewTask builds a usable SwarmingRpcsNewTaskRequest from the
// JobDefinition, incorporating all of the extra bits of the JobDefinition.
func (jd *JobDefinition) GetSwarmingNewTask(ctx context.Context, arc *archiver.Archiver, swarmingServer string) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	purl, err := url.Parse(swarmingServer)
	if err != nil {
		return nil, err
	}
	swarmingHost := purl.Host

	st := *jd.S.SwarmingTask
	st.Properties = &(*st.Properties)

	// Copy+modify the command
	st.Properties.Command = append([]string(nil), st.Properties.Command...)
	var properties string
	for i, arg := range st.Properties.Command {
		switch arg {
		case recipePropertiesJSON:
			if properties == "" {
				propertiesBytes, err := json.Marshal(jd.U.RecipeProperties)
				if err != nil {
					return nil, err
				}
				properties = string(propertiesBytes)
			}
			st.Properties.Command[i] = properties

		case recipeName:
			st.Properties.Command[i] = jd.U.RecipeName

		default:
			st.Properties.Command[i] = strings.Replace(arg,
				"${swarming_hostname}", swarmingHost, -1)
		}
	}

	// modify the tags
	st.Tags = append([]string(nil), st.Tags...)
	for i, t := range st.Tags {
		st.Tags[i] = strings.Replace(t, "${swarming_hostname}", swarmingHost, -1)
	}

	toCombine := isolated.HexDigests{}
	if st.Properties.InputsRef != nil {
		toCombine = append(toCombine, isolated.HexDigest(st.Properties.InputsRef.Isolated))
	}

	if jd.U.RecipeIsolatedSource != nil {
		toCombine = append(toCombine, isolated.HexDigest(jd.U.RecipeIsolatedSource.Isolated))
	}

	// Inject the recipe bundle, or combine it with the existing isolate, if
	// necessary.
	newHash, err := combineIsolates(ctx, arc, toCombine...)
	if err != nil {
		return nil, err
	}
	if newHash != "" {
		st.Properties.InputsRef = &swarming.SwarmingRpcsFilesRef{
			Isolated: string(newHash),
		}
	}

	// these are safe to call with nil recievers
	jd.U.RecipeIsolatedSource.AddToTask(&st)
	jd.U.RecipeProdSource.AddToTask(&st)

	for _, itm := range jd.S.PrefixPathEnvs {
		st.Properties.Command = append(st.Properties.Command,
			"-prefix-path-env", itm)
	}

	exfiltrateMap := func(m map[string]string) []*swarming.SwarmingRpcsStringPair {
		if len(m) == 0 {
			return nil
		}
		ret := make([]*swarming.SwarmingRpcsStringPair, 0, len(m))
		for k, v := range m {
			ret = append(ret, &swarming.SwarmingRpcsStringPair{Key: k, Value: v})
		}
		return ret
	}
	st.Properties.Env = exfiltrateMap(jd.S.Env)
	st.Properties.Dimensions = exfiltrateMap(jd.U.Dimensions)

	for subdir, pkgsVers := range jd.S.CipdPkgs {
		for pkg, ver := range pkgsVers {
			st.Properties.CipdInput.Packages = append(
				st.Properties.CipdInput.Packages,
				&swarming.SwarmingRpcsCipdPackage{
					Path:        subdir,
					PackageName: pkg,
					Version:     ver,
				})
		}
	}

	return &st, nil
}
