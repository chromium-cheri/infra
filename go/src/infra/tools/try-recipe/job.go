// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"strings"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/client/archiver"
	swarming "github.com/luci/luci-go/common/api/swarming/swarming/v1"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/isolated"
	logdog_types "github.com/luci/luci-go/logdog/common/types"
)

const recipeCheckoutDir = "recipe-checkout-dir"

// RecipeIsolatedSource instructs the JobDefinition to obtain its recipe from an
// isolated recipe bundle.
type RecipeIsolatedSource struct {
	Isolated string `json:"isolated"`
}

// AddToTask adjusts the swarming task to include the isolated recipe source.
func (r *RecipeIsolatedSource) AddToTask(ctx context.Context, arc *archiver.Archiver, tsk *swarming.SwarmingRpcsNewTaskRequest) error {
	if r == nil {
		return nil
	}
	tsk.Properties.Command = append(tsk.Properties.Command,
		"-checkout-dir", recipeCheckoutDir,
	)

	iso := r.Isolated
	if tsk.Properties.InputsRef.Isolated != "" {
		newHash, err := combineIsolates(ctx, arc,
			isolated.HexDigest(tsk.Properties.InputsRef.Isolated),
			isolated.HexDigest(r.Isolated))
		if err != nil {
			return err
		}
		iso = string(newHash)
	}
	tsk.Properties.InputsRef.Isolated = iso
	return nil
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

// AddToTask adds all the elements of Userland to she
// SwarmingRpcsNewTaskRequest.
func (u *Userland) AddToTask(ctx context.Context, arc *archiver.Archiver, st *swarming.SwarmingRpcsNewTaskRequest) error {
	u.RecipeProdSource.AddToTask(st)
	if err := u.RecipeIsolatedSource.AddToTask(ctx, arc, st); err != nil {
		return err
	}

	if u.RecipeName != "" {
		st.Properties.Command = append(st.Properties.Command,
			"-recipe", u.RecipeName)
	}

	if len(u.RecipeProperties) > 0 {
		propertiesBytes, err := json.Marshal(u.RecipeProperties)
		if err != nil {
			return err
		}
		st.Properties.Command = append(st.Properties.Command,
			"-properties", string(propertiesBytes))
	}

	st.Properties.Dimensions = exfiltrateMap(u.Dimensions)

	return nil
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

	LogdogLocation string `json:"logdog_location"`

	SwarmingTask *swarming.SwarmingRpcsNewTaskRequest `json:"swarming_task"`
}

// AddToTask adds this isolate to the task, combining it with the task's
// existing isolate hash, if necessary.
func (s *Systemland) AddToTask(swarmingHost string, st *swarming.SwarmingRpcsNewTaskRequest) error {
	st.Properties.Env = exfiltrateMap(s.Env)

	for _, itm := range s.PrefixPathEnvs {
		st.Properties.Command = append(st.Properties.Command,
			"-prefix-path-env", itm)
	}

	for subdir, pkgsVers := range s.CipdPkgs {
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

	if s.LogdogLocation != "" {
		loc := strings.Replace(s.LogdogLocation, "${swarming_hostname}", swarmingHost, -1)
		st.Properties.Command = append(st.Properties.Command,
			"-logdog-annotation-url", loc)
		st.Tags = append(st.Tags, "log_location:"+loc)
	}

	return nil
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
	SwarmingHostname string `json:"swarming_hostname"`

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
	deleteFn := func(value string) error { return nil }

	// This is a map of flag to a processing function.
	//
	// The processing function is expected to absorb the information from the flag
	// somewhere into the JobDefinition. The flag and its value will be removed
	// from the SwarmingRpcsNewTaskRequest in the process.
	toProcess := map[string]func(value string) error{
		"-properties": func(value string) error {
			ret.U.RecipeProperties = map[string]interface{}{}
			if err := json.NewDecoder(strings.NewReader(value)).Decode(&ret.U.RecipeProperties); err != nil {
				return errors.Annotate(err).Reason("decoding -properties JSON").Err()
			}
			return nil
		},

		"-recipe": func(value string) error {
			ret.U.RecipeName = value
			return nil
		},

		// we need to remove this so that it doesn't conflict with the replacement
		// in -repository.
		"-checkout-dir": deleteFn,

		"-repository": func(value string) error {
			if ret.U.RecipeProdSource == nil {
				ret.U.RecipeProdSource = &RecipeProdSource{}
			}
			ret.U.RecipeProdSource.Repo = value
			return nil
		},

		"-revision": func(value string) error {
			if ret.U.RecipeProdSource == nil {
				ret.U.RecipeProdSource = &RecipeProdSource{}
			}
			ret.U.RecipeProdSource.Revision = value
			return nil
		},

		"-prefix-path-env": func(value string) error {
			ret.S.PrefixPathEnvs = append(ret.S.PrefixPathEnvs, value)
			return nil
		},

		"-logdog-annotation-url": func(value string) error {
			parsed, err := logdog_types.ParseURL(value)
			if err != nil {
				return err
			}

			prefix, name := parsed.Path.Split()
			prefix = "swarm/${swarming_hostname}/${swarming_run_id}"
			parsed.Path = prefix.Join(name)

			// unfortunately, the logdog prefix stuff is smart and URL escapes shit :D
			value = strings.NewReplacer("%7B", "{", "%7D", "}").Replace(parsed.String())
			ret.S.LogdogLocation = value
			return nil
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
				if err := fn(toks[1]); err != nil {
					return nil, err
				}
			} else {
				if i+1 >= len(r.Properties.Command) {
					return nil, errors.
						Reason("%(arg)s in task definition, but no flag value found").
						D("arg", arg).
						Err()
				}

				if err := fn(r.Properties.Command[i+1]); err != nil {
					return nil, err
				}
				skip = true
			}
		}
	}

	ret.S.SwarmingTask.Properties.Command = newCmd

	if ret.S.LogdogLocation != "" {
		newTags := make([]string, 0, len(r.Tags))

		for _, t := range r.Tags {
			if !strings.HasPrefix(t, "log_location:") {
				newTags = append(newTags, t)
			}
		}
		ret.S.SwarmingTask.Tags = newTags
	}

	ret.S.SwarmingTask.Properties.Command = newCmd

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

// SwarmingHostname allows you to modify the current SwarmingHostname used by this
// try-recipe pipeline. Note that the isolated server is derived from this, so
// if you're editing this value, do so before passing the JobDefinition through
// the `isolate` subcommand.
func (ejd *EditJobDefinition) SwarmingHostname(host string) {
	if host == "" {
		return
	}
	ejd.tweak(func(ejd *EditJobDefinition) error {
		ejd.jd.SwarmingHostname = host
		return nil
	})
}

func exfiltrateMap(m map[string]string) []*swarming.SwarmingRpcsStringPair {
	if len(m) == 0 {
		return nil
	}
	ret := make([]*swarming.SwarmingRpcsStringPair, 0, len(m))
	for k, v := range m {
		ret = append(ret, &swarming.SwarmingRpcsStringPair{Key: k, Value: v})
	}
	return ret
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
func (jd *JobDefinition) GetSwarmingNewTask(ctx context.Context, arc *archiver.Archiver) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	st := *jd.S.SwarmingTask
	st.Properties = &(*st.Properties)

	if err := jd.U.AddToTask(ctx, arc, &st); err != nil {
		return nil, err
	}

	if err := jd.S.AddToTask(jd.SwarmingHostname, &st); err != nil {
		return nil, err
	}

	return &st, nil
}
