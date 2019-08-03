// Copyright 2019 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"flag"
	"infra/tools/kitchen/cookflags"
	"strings"

	"go.chromium.org/luci/client/archiver"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"
	logdog_types "go.chromium.org/luci/logdog/common/types"
	"golang.org/x/net/context"
)

const recipeCheckoutDir = "recipe-checkout-dir"

func (js *JobSlice) applyKitchen(ctx context.Context, logPrefix logdog_types.StreamName, ts *swarming.SwarmingRpcsTaskSlice, arc *archiver.Archiver) (extraTags []string, err error) {
	props := ts.Properties
	args := &(*js.S.KitchenArgs)

	// generate AnnotationURL, if needed, and add it to tags
	if strings.Contains(string(args.AnnotationURL.Path), generateLogdogToken) {
		args.AnnotationURL.Path = logdog_types.StreamPath(strings.Replace(
			string(args.AnnotationURL.Path), generateLogdogToken,
			string(logPrefix), -1))
	}
	if !args.AnnotationURL.IsZero() {
		extraTags = append(extraTags,
			"allow_milo:1",
			"log_location:"+args.AnnotationURL.String(),
		)
	}

	isoHash, cipdSource, err := js.U.ResolveRecipes(ctx, arc, props)
	switch {
	case err != nil:
		return
	case isoHash != "":
		args.CheckoutDir = recipeCheckoutDir
		// TODO(iannucci): add recipe_repository swarming tag
		// `led isolate` should be able to capture this and embed in the
		// JobDefinition.
	case cipdSource != nil:
		args.CheckoutDir = recipeCheckoutDir
		extraTags = append(extraTags, "recipe_package:"+cipdSource.Package)
	}

	if js.U.RecipeName != "" {
		args.RecipeName = js.U.RecipeName
		extraTags = append(extraTags, "recipe_name:"+js.U.RecipeName)
	}

	if len(js.U.RecipeProperties) > 0 {
		args.Properties = js.U.RecipeProperties
		args.PropertiesFile = ""
	}

	props.Command = append(
		[]string{"kitchen${EXECUTABLE_SUFFIX}", "cook"}, args.Dump()...)

	return
}

func parseKitchenCLI(props *swarming.SwarmingRpcsTaskProperties, s *Systemland, u *Userland) error {
	cf := &cookflags.CookFlags{}

	fs := flag.NewFlagSet("kitchen_cook", flag.ContinueOnError)
	cf.Register(fs)
	if err := fs.Parse(props.Command[2:]); err != nil {
		return errors.Annotate(err, "parsing kitchen cook args").Err()
	}
	props.Command = nil

	// We aren't going to be a real buildbucket job, so we won't have a way
	// to upload build.proto's to buildbucket.
	cf.CallUpdateBuild = false

	if !cf.AnnotationURL.IsZero() {
		// annotation urls are one-time use; if we got one as part of the new
		// task request, the odds are that it's already been used. We do this
		// replacement here so that when we launch the task we can generate
		// a unique annotation url.
		prefix, path := cf.AnnotationURL.Path.Split()
		prefix = generateLogdogToken
		cf.AnnotationURL.Path = prefix.AsPathPrefix(path)

		if cipdRecipe, ok := s.CipdPkgs[cf.CheckoutDir]; ok {
			pkgname, vers := "", ""
			for pkgname, vers = range cipdRecipe {
				break
			}
			delete(s.CipdPkgs[cf.CheckoutDir], pkgname)
			u.RecipeCIPDSource = &RecipeCIPDSource{pkgname, vers}
		} else if iso := props.InputsRef.Isolated; iso != "" {
			// TODO(iannucci): actually separate recipe files from the isolated
			// instead of assuming the whole thing is recipes.
			u.RecipeIsolatedHash = iso
			props.InputsRef.Isolated = ""
		}

		u.RecipeName = cf.RecipeName
		cf.RecipeName = ""

		u.RecipeProperties = cf.Properties
		cf.Properties = nil
	}

	s.KitchenArgs = cf
	return nil
}
