// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/hex"
	"regexp"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/luci/client/archiver"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/rand/cryptorand"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
	logdog_types "go.chromium.org/luci/logdog/common/types"
)

const (
	generateLogdogToken = "TRY_RECIPE_GENERATE_LOGDOG_TOKEN"
	ledJobNamePrefix    = "led: "
	kitchenArg0         = "kitchen${EXECUTABLE_SUFFIX}"
	luciRunnerArg0      = "luci_runner${EXECUTABLE_SUFFIX}"
)

// JobSliceFromTaskSlice returns a JobSlice parsed from a SwarmingRpcsTaskSlice.
func JobSliceFromTaskSlice(ts *swarming.SwarmingRpcsTaskSlice) (*JobSlice, error) {
	ingestMap := func(pairs *[]*swarming.SwarmingRpcsStringPair) map[string]string {
		ret := make(map[string]string, len(*pairs))
		for _, p := range *pairs {
			ret[p.Key] = p.Value
		}
		*pairs = nil
		return ret
	}

	ret := &JobSlice{}
	ret.S.TaskSlice = ts
	props := ts.Properties

	ret.S.Env = ingestMap(&props.Env)
	ret.S.CipdPkgs = map[string]map[string]string{}
	for _, pkg := range props.CipdInput.Packages {
		if _, ok := ret.S.CipdPkgs[pkg.Path]; !ok {
			ret.S.CipdPkgs[pkg.Path] = map[string]string{}
		}
		ret.S.CipdPkgs[pkg.Path][pkg.PackageName] = pkg.Version
	}
	props.CipdInput.Packages = nil
	if props.CipdInput.Server == "" && props.CipdInput.ClientPackage == nil {
		props.CipdInput = nil
	}

	if len(props.Command) > 2 {
		if props.Command[0] == kitchenArg0 && props.Command[1] == "cook" {
			ret.U.Dimensions = ingestMap(&props.Dimensions)
			if err := parseKitchenCLI(props, &ret.S, &ret.U); err != nil {
				return nil, err
			}
		} else if props.Command[0] == luciRunnerArg0 {
			ts.ExpirationSecs = 0
			if err := parseLUCIRunnerCLI(props, &ret.S, &ret.U); err != nil {
				return nil, err
			}
		}
	}

	return ret, nil
}

// JobDefinitionFromNewTaskRequest generates a new JobDefinition by parsing the
// given SwarmingRpcsNewTaskRequest. It expects that the
// SwarmingRpcsNewTaskRequest is for a swarmbucket-originating job (or at least
// looks like one :)).
func JobDefinitionFromNewTaskRequest(r *swarming.SwarmingRpcsNewTaskRequest) (*JobDefinition, error) {
	numSlices := len(r.TaskSlices)
	if numSlices == 0 {
		numSlices = 1
	}
	ret := &JobDefinition{
		TopLevel: &ToplevelFields{
			r.Name,
			r.Priority,
			r.ServiceAccount,
			r.Tags,
			r.User,
		},
		Slices: make([]*JobSlice, numSlices),
	}

	me := errors.NewLazyMultiError(numSlices)
	var err error
	if len(r.TaskSlices) > 0 {
		for i := range ret.Slices {
			ret.Slices[i], err = JobSliceFromTaskSlice(r.TaskSlices[i])
			me.Assign(i, err)
			if ret.Slices[i].S.LUCIRunnerArgs != nil {
				if i != 0 {
					// someone would have to hand craft a pretty wacky job to hit this.
					panic("mixed luci_runner/non-luci_runner tasks not implemented")
				}
				// this is a luci_runner task, just keep the first slice. We'll inflate
				// the rest at launch time.
				ret.Slices = []*JobSlice{ret.Slices[0]}
				break
			}
		}
	} else {
		ret.Slices[0], err = JobSliceFromTaskSlice(&swarming.SwarmingRpcsTaskSlice{
			ExpirationSecs: r.ExpirationSecs,
			Properties:     r.Properties,
		})
	}

	ret.TopLevel.Tags = trimTags(ret.TopLevel.Tags, []string{
		"luci_project:",
		"recipe_package:", // re-added by Userland.apply
	})

	// prepend the name by default. This can be removed by manually editing the
	// job definition before launching it.
	if !strings.HasPrefix(ret.TopLevel.Name, ledJobNamePrefix) {
		ret.TopLevel.Name = ledJobNamePrefix + ret.TopLevel.Name
	}

	// Default all led tasks to experimental
	ejd := EditJobDefinition{ret, me.Get()}
	ejd.Experimental("true")

	return ret, ejd.err
}

func (tl *ToplevelFields) apply(st *swarming.SwarmingRpcsNewTaskRequest) {
	st.Name = tl.Name
	st.Priority = tl.Priority
	st.ServiceAccount = tl.ServiceAccount
	st.Tags = append([]string{}, tl.Tags...)
	st.User = tl.User
}

func (js *JobSlice) gen() (ret *swarming.SwarmingRpcsTaskSlice) {
	ret = &(*js.S.TaskSlice)

	ret.Properties.Dimensions = exfiltrateMap(js.U.Dimensions)
	ret.Properties.Env = exfiltrateMap(js.S.Env)

	if len(js.S.CipdPkgs) > 0 {
		if ret.Properties.CipdInput == nil {
			ret.Properties.CipdInput = &swarming.SwarmingRpcsCipdInput{}
		}
		for subdir, pkgsVers := range js.S.CipdPkgs {
			for pkg, ver := range pkgsVers {
				ret.Properties.CipdInput.Packages = append(
					ret.Properties.CipdInput.Packages,
					&swarming.SwarmingRpcsCipdPackage{
						Path:        subdir,
						PackageName: pkg,
						Version:     ver,
					})
			}
		}
	}

	return
}

// GetSwarmingNewTask builds a usable SwarmingRpcsNewTaskRequest from the
// JobDefinition, incorporating all of the extra bits of the JobDefinition.
func (jd *JobDefinition) GetSwarmingNewTask(ctx context.Context, uid string, isoClient *isolatedclient.Client) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	arc := mkArchiver(ctx, isoClient)

	st := &swarming.SwarmingRpcsNewTaskRequest{}
	jd.TopLevel.apply(st)
	prefix, err := generateLogdogStream(ctx, uid)
	if err != nil {
		return nil, errors.Annotate(err, "generating logdog prefix").Err()
	}
	if jd.Slices[0].S.LUCIRunnerArgs != nil {
		if len(jd.Slices) != 1 {
			panic("cannot use luci_runner spec with more than once slice")
		}
		baseSlice := jd.Slices[0].gen()
		extraTags, dims, err := jd.Slices[0].applyLUCIRunner(ctx, prefix, baseSlice, arc, jd)
		if err != nil {
			return nil, errors.Annotate(err, "generating TaskSlice 0").Err()
		}
		st.Tags = append(st.Tags, extraTags...)
		st.TaskSlices = dims.expand(baseSlice)
	} else {
		for i, s := range jd.Slices {
			if s.S.LUCIRunnerArgs != nil {
				panic("cannot use luci_runner spec with more than once slice")
			}
			slc := s.gen()
			var extraTags []string
			if s.S.KitchenArgs != nil {
				if extraTags, err = s.applyKitchen(ctx, prefix, slc, arc); err != nil {
					return nil, errors.Annotate(err, "generating TaskSlice %d", i).Err()
				}
			}
			// HACK(iannucci): Technically the swarming task could define task slice
			// fallbacks which had e.g. different logdog URLs or different recipe
			// versions. In practice, with buildbucket/kitchen, we don't do this, so the
			// `firstSliceTags` thing should be fine.
			if i == 0 {
				st.Tags = append(st.Tags, extraTags...)
			}
			st.TaskSlices = append(st.TaskSlices, slc)
		}
	}
	return st, nil
}

// ResolveRecipes resolves the recipes from Userland to either a single isolated
// hash, or a CIPD package.
//
// If the swarming task has an isolated hash already, this will merge the
// isolated hash in props with the one for the recipes.
func (u *Userland) ResolveRecipes(ctx context.Context, arc *archiver.Archiver, props *swarming.SwarmingRpcsTaskProperties) (isoHash string, cipdSource *RecipeCIPDSource, err error) {
	if u.RecipeIsolatedHash != "" {
		isoHash = u.RecipeIsolatedHash
		if props.InputsRef == nil {
			props.InputsRef = &swarming.SwarmingRpcsFilesRef{}
		}
		if props.InputsRef.Isolated != "" {
			toCombine := isolated.HexDigests{
				isolated.HexDigest(isoHash),
				isolated.HexDigest(props.InputsRef.Isolated),
			}
			// TODO(maruel): Confirm the namespace here is compatible with arc's.
			h := isolated.GetHash(props.InputsRef.Namespace)
			var newHash isolated.HexDigest
			newHash, err = combineIsolates(ctx, arc, h, toCombine...)
			if err != nil {
				err = errors.Annotate(err, "combining isolateds").Err()
				return
			}
			isoHash = string(newHash)
		}
	} else if u.RecipeCIPDSource != nil {
		cipdSource = u.RecipeCIPDSource

		if props.CipdInput == nil {
			props.CipdInput = &swarming.SwarmingRpcsCipdInput{}
		}
		props.CipdInput.Packages = append(
			props.CipdInput.Packages, &swarming.SwarmingRpcsCipdPackage{
				Path:        recipeCheckoutDir,
				PackageName: cipdSource.Package,
				Version:     cipdSource.Version,
			})
	}

	return
}

// Private stuff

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

func generateLogdogStream(ctx context.Context, uid string) (prefix logdog_types.StreamName, err error) {
	buf := make([]byte, 32)
	if _, err := cryptorand.Read(ctx, buf); err != nil {
		return "", errors.Annotate(err, "generating random token").Err()
	}
	return logdog_types.MakeStreamName("", "led", uid, hex.EncodeToString(buf))
}

func trimTags(tags []string, keepPrefixes []string) []string {
	quoted := make([]string, len(keepPrefixes))
	for i, p := range keepPrefixes {
		quoted[i] = regexp.QuoteMeta(p)
	}
	re := regexp.MustCompile("(" + strings.Join(quoted, ")|(") + ")")
	newTags := make([]string, 0, len(tags))
	for _, t := range tags {
		if re.MatchString(t) {
			newTags = append(newTags, t)
		}
	}
	return newTags
}
