// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"infra/cros/cmd/version_bumper/execute"

	vpb "go.chromium.org/chromiumos/infra/proto/go/chromiumos/version_bumper"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

// Parse and validate args.
func parseArgs() (*vpb.BumpVersionRequest, error) {
	flag.String("output", "", "flag passed in by luciexe")

	chromiumosOverlayRepo := flag.String("chromiumos_overlay_repo", "", "Full path to the local checkout of the chromiumos-overlay project.")

	bumpMilestone := flag.Bool("bump_milestone_component", false,
		"Bump the milestone version component (e.g. 89 in R89.13729.0.0).")
	bumpBuild := flag.Bool("bump_build_component", false,
		"Bump the build version component (e.g. 13729 in R89.13729.0.0).")
	bumpBranch := flag.Bool("bump_branch_component", false,
		"Bump the branch version component (e.g. 45 in R89.13729.45.0).")
	bumpPatch := flag.Bool("bump_patch_component", false,
		"Bump the milestone version component (e.g. 1 in R89.13729.45.1).")
	flag.Parse()

	if *chromiumosOverlayRepo == "" {
		return nil, fmt.Errorf("--chromiumos_overlay_repo required")
	} else if _, err := os.Stat(*chromiumosOverlayRepo); os.IsNotExist(err) {
		return nil, fmt.Errorf("path %s does not exist", *chromiumosOverlayRepo)
	}

	componentToBump := vpb.BumpVersionRequest_COMPONENT_TYPE_UNSPECIFIED
	count := 0
	for _, t := range []bool{*bumpMilestone, *bumpBuild, *bumpBranch, *bumpPatch} {
		if t {
			count++
		}
	}

	if count > 1 {
		return nil,
			fmt.Errorf("only one of --bump_milestone_component, --bump_build_component, " +
				"--bump_branch_component, and --bump_patch_component can be set")
	} else if *bumpMilestone {
		componentToBump = vpb.BumpVersionRequest_COMPONENT_TYPE_MILESTONE
	} else if *bumpBuild {
		componentToBump = vpb.BumpVersionRequest_COMPONENT_TYPE_BUILD
	} else if *bumpBranch {
		componentToBump = vpb.BumpVersionRequest_COMPONENT_TYPE_BRANCH
	} else if *bumpPatch {
		componentToBump = vpb.BumpVersionRequest_COMPONENT_TYPE_PATCH
	}
	return &vpb.BumpVersionRequest{
		ChromiumosOverlayRepo: *chromiumosOverlayRepo,
		ComponentToBump:       componentToBump,
	}, nil
}

func main() {
	// Print usage.
	flag.Usage = func() {
		flag.PrintDefaults()
		os.Exit(2)
	}

	input, err := parseArgs()
	if err != nil {
		fmt.Printf("%v", err.Error())
		flag.Usage()
		os.Exit(2)
	}
	var writeOutputProps func(*vpb.BumpVersionResponse)
	var mergeOutputProps func(*vpb.BumpVersionResponse)

	build.Main(input, &writeOutputProps, &mergeOutputProps,
		func(ctx context.Context, args []string, st *build.State) error {
			logging.Infof(ctx, "have input %v", input)
			execute.Run(ctx, input)
			// input was parsed from build.Input.Properties
			writeOutputProps(&vpb.BumpVersionResponse{ErrorSummaryMarkdown: "success"})
			return nil
		},
	)
}
