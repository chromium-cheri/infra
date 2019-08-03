// Copyright 2019 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"context"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	structpb "github.com/golang/protobuf/ptypes/struct"
	"go.chromium.org/luci/buildbucket/luciexe/runner"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/client/archiver"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
	logdog_types "go.chromium.org/luci/logdog/common/types"
)

func parseLUCIRunnerCLI(props *swarming.SwarmingRpcsTaskProperties, s *Systemland, u *Userland) error {
	args, err := runner.ParseArgs(props.Command[1:])
	if err != nil {
		return err
	}

	// 1: error out if unknown fields exist
	// TODO(iannucci): Find a way to preserve these to allow `led` to be forward
	// compatible. The trouble is that we'll need some custom merging logic to
	// deal with repeated message fields.
	//
	// For example, say we have a `repeated M` in the input, and we add a new
	// field to M. The build we parse from `led get-builder` has 2 M's with this
	// field set. We could extract this like:
	//
	//    binaryEncoding([]M{{Field: "value"}, {Field: "value"})
	//
	// And the "known" fields look like:
	//
	//    jsonEncoding([]M{{Known: true}, {Known: true})
	//
	// At this point, we could parse and merge these two fields and get the
	// original message back. However, the user is allowed to edit the known
	// fields, and so they change this to:
	//
	//    jsonEncoding([]M{{Known: true}, {Known: true}, {Known: true})
	//
	// Oops! Now what? Do we merge the unknown fields into index 0++1? 1++2?
	// Panic?
	//
	// So, for now, we just reject unknown fields. Rolling led is pretty easy, so
	// *shrug*.
	trimmed := proto.Clone(args)
	proto.DiscardUnknown(trimmed)
	if !proto.Equal(args, trimmed) {
		return errors.New(
			"luci_runner argument has unknown fields!  " +
				"You must update to a newer version of led to work with this build.")
	}
	props.Command = nil

	// 2: save known fields
	s.LUCIRunnerArgs = args

	// 3: adjust annotation URL
	s.LUCIRunnerArgs.Build.Infra.Logdog.Prefix = generateLogdogToken

	// 4: extract recipe information
	if cipdRecipe, ok := s.CipdPkgs[args.ExecutableDir]; ok {
		pkgname, vers := "", ""
		for pkgname, vers = range cipdRecipe {
			break
		}
		delete(s.CipdPkgs[args.ExecutableDir], pkgname)
		args.Build.Exe = nil
		args.Build.Infra.Recipe = nil
		u.RecipeCIPDSource = &RecipeCIPDSource{pkgname, vers}
	} else if iso := props.InputsRef.Isolated; iso != "" {
		// TODO(iannucci): actually separate recipe files from the isolated
		// instead of assuming the whole thing is recipes.
		u.RecipeIsolatedHash = iso
		props.InputsRef.Isolated = ""
	}

	if input := args.GetBuild().GetInput(); input != nil && input.Properties != nil {
		jsonProps, err := (&jsonpb.Marshaler{
			OrigName: true,
		}).MarshalToString(input.Properties)
		if err != nil {
			return errors.Annotate(err, "while marshaling properties").Err()
		}
		err = json.NewDecoder(strings.NewReader(jsonProps)).Decode(&u.RecipeProperties)
		if err != nil {
			return errors.Annotate(err, "while parsing marshaled properties").Err()
		}
		if recipeI, ok := u.RecipeProperties["recipe"]; ok {
			u.RecipeName = recipeI.(string)
			delete(u.RecipeProperties, "recipe")
		}
		input.Properties = nil
	}

	// These we populate from args on launch
	props.Caches = nil
	props.Containment = nil
	props.ExecutionTimeoutSecs = 0
	// computed from args.infra.swarming.task_dimensions ++ infra.swarming.caches
	props.Dimensions = nil

	// Strip out PATH EnvPrefix entries derived from caches
	cachePaths := map[string]stringset.Set{}
	for _, cache := range args.Build.Infra.Swarming.Caches {
		if cache.EnvVar != "" {
			if cachePaths[cache.EnvVar] == nil {
				cachePaths[cache.EnvVar] = stringset.New(1)
			}
			cachePaths[cache.EnvVar].Add(strings.Join(
				[]string{args.CacheDir, cache.Path},
				"/",
			))
		}
	}
	for i := len(props.EnvPrefixes) - 1; i >= 0; i-- {
		pfx := props.EnvPrefixes[i]
		newValue := make([]string, 0, len(pfx.Value))
		for _, v := range pfx.Value {
			if !cachePaths[pfx.Key].Has(v) {
				newValue = append(newValue, v)
			}
		}
		if len(newValue) > 0 {
			pfx.Value = newValue
		} else {
			lastIdx := len(props.EnvPrefixes) - 1
			props.EnvPrefixes[i] = props.EnvPrefixes[lastIdx]
			props.EnvPrefixes = props.EnvPrefixes[:lastIdx]
		}
	}

	// These we populate from the JobDefinition on launch
	args.Build.Infra.Swarming.Hostname = ""
	args.Build.Infra.Swarming.TaskServiceAccount = ""
	args.Build.Infra.Swarming.Priority = 0

	return nil
}

type dimsByTime map[int64][]*swarming.SwarmingRpcsStringPair

func (d dimsByTime) expand(base *swarming.SwarmingRpcsTaskSlice) (ret []*swarming.SwarmingRpcsTaskSlice) {
	if len(d) == 0 {
		ret = append(ret, base)
		return
	}

	sliceTimes := make([]struct {
		time     int64
		diffTime int64
		dims     []*swarming.SwarmingRpcsStringPair
	}, len(d)+1)
	i := 0
	for time, dims := range d {
		sliceTimes[i].time = time
		sliceTimes[i].dims = dims
		i++
	}
	sliceTimes[len(d)].time = base.ExpirationSecs
	sliceTimes[len(d)].dims = base.Properties.Dimensions
	sort.Slice(sliceTimes, func(i, j int) bool {
		return sliceTimes[i].time < sliceTimes[j].time
	})
	for i := len(sliceTimes) - 1; i >= 0; i-- {
		sliceTimes[i].diffTime = sliceTimes[i].time
		if i > 0 {
			sliceTimes[i].diffTime -= sliceTimes[i-1].time
		}
		if i < len(sliceTimes)-1 {
			sliceTimes[i].dims = append(sliceTimes[i].dims, sliceTimes[i+1].dims...)
		}
	}
	fmt.Fprintf(os.Stderr, "GOT: %+v\n", sliceTimes)

	ret = make([]*swarming.SwarmingRpcsTaskSlice, len(sliceTimes))
	for i, st := range sliceTimes {
		ts, props := *base, *base.Properties
		ts.Properties = &props

		ts.ExpirationSecs = st.diffTime
		ts.Properties.Dimensions = st.dims

		ret[i] = &ts
	}

	return
}

func (js *JobSlice) applyLUCIRunner(ctx context.Context, logPrefix logdog_types.StreamName, ts *swarming.SwarmingRpcsTaskSlice, arc *archiver.Archiver, jd *JobDefinition) (extraTags []string, dims dimsByTime, err error) {
	props := ts.Properties
	args := &(*js.S.LUCIRunnerArgs)
	if args.Build == nil {
		args.Build = &bbpb.Build{}
	}
	if args.Build.Infra == nil {
		args.Build.Infra = &bbpb.BuildInfra{}
	}
	if args.Build.Infra.Recipe == nil {
		args.Build.Infra.Recipe = &bbpb.BuildInfra_Recipe{}
	}
	if args.Build.Exe == nil {
		args.Build.Exe = &bbpb.Executable{}
	}
	if args.Build.Infra.Swarming == nil {
		args.Build.Infra.Swarming = &bbpb.BuildInfra_Swarming{}
	}

	if args.Build.Input == nil {
		args.Build.Input = &bbpb.Build_Input{}
	}

	if ld := args.Build.Infra.GetLogdog(); ld != nil {
		if ld.Prefix == generateLogdogToken {
			ld.Prefix = string(logPrefix)
		}
		if ld.Prefix != "" {
			extraTags = append(extraTags, fmt.Sprintf(
				"log_location:logdog://%s/%s/%s/+/build.proto",
				ld.Hostname, ld.Project, ld.Prefix))
		}
	}

	isoHash, cipdSource, err := js.U.ResolveRecipes(ctx, arc, props)
	switch {
	case err != nil:
		return
	case isoHash != "":
		args.ExecutableDir = recipeCheckoutDir
	case cipdSource != nil:
		args.ExecutableDir = recipeCheckoutDir
		args.Build.Infra.Recipe.CipdPackage = cipdSource.Package
		args.Build.Exe.CipdPackage = cipdSource.Package
		args.Build.Exe.CipdVersion = cipdSource.Version
		extraTags = append(extraTags, "recipe_package:"+cipdSource.Package)
	}

	if js.U.RecipeName != "" {
		args.Build.Infra.Recipe.Name = js.U.RecipeName
		extraTags = append(extraTags, "recipe_name:"+js.U.RecipeName)
	}

	if len(js.U.RecipeProperties) > 0 {
		var marshalled []byte
		if marshalled, err = json.Marshal(js.U.RecipeProperties); err != nil {
			err = errors.Annotate(err, "while marshalling RecipeProperties").Err()
			return
		}

		args.Build.Input.Properties = &structpb.Struct{}
		err = errors.Annotate(
			jsonpb.Unmarshal(bytes.NewReader(marshalled), args.Build.Input.Properties),
			"while unmarshalling RecipeProperties").Err()
	}

	swarm := args.Build.Infra.Swarming
	swarm.Hostname = jd.SwarmingHostname
	swarm.TaskServiceAccount = jd.TopLevel.ServiceAccount
	swarm.Priority = int32(jd.TopLevel.Priority)
	envPrefixesToAdd := map[string][]string{}
	for _, cache := range swarm.Caches {
		props.Caches = append(props.Caches, &swarming.SwarmingRpcsCacheEntry{
			Name: cache.Name, Path: cache.Path})
		if cache.EnvVar != "" {
			envPrefixesToAdd[cache.EnvVar] = append(
				envPrefixesToAdd[cache.EnvVar],
				strings.Join([]string{args.CacheDir, cache.Path}, "/"),
			)
		}
	}
	for _, pfx := range props.EnvPrefixes {
		pfx.Value = append(pfx.Value, envPrefixesToAdd[pfx.Key]...)
		delete(envPrefixesToAdd, pfx.Key)
	}
	for key, toAdd := range envPrefixesToAdd {
		props.EnvPrefixes = append(props.EnvPrefixes, &swarming.SwarmingRpcsStringListPair{
			Key: key, Value: toAdd,
		})
	}

	dims = dimsByTime{}
	for _, cache := range swarm.Caches {
		if s := cache.WaitForWarmCache.Seconds; s != 0 {
			dims[s] = append(dims[s], &swarming.SwarmingRpcsStringPair{
				Key: "caches", Value: cache.Name})
		}
	}
	for _, dim := range swarm.TaskDimensions {
		s := dim.Expiration.Seconds
		dims[s] = append(dims[s], &swarming.SwarmingRpcsStringPair{
			Key: dim.Key, Value: dim.Value})
	}
	props.Dimensions = dims[0]
	props.ExecutionTimeoutSecs = args.Build.ExecutionTimeout.Seconds
	delete(dims, 0)

	if con := swarm.Containment; con != nil {
		props.Containment = &swarming.SwarmingRpcsContainment{
			ContainmentType:           con.ContainmentType.String(),
			LimitProcesses:            con.LimitProcesses,
			LimitTotalCommittedMemory: con.LimitTotalCommittedMemory,
			LowerPriority:             con.LowerPriority,
		}
	}

	// must be last
	props.Command = append([]string{luciRunnerArg0}, runner.UnparseArgs(args)...)

	ts.ExpirationSecs = args.Build.SchedulingTimeout.Seconds
	return
}
