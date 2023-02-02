package main

import (
	"context"

	"go.chromium.org/luci/luciexe/build"
)

// Entry-point for compiled build-wheels binary.
func main() {
	build.Main(nil, nil, nil, func(ctx context.Context, userArgs []string, state *build.State) error {
		dryrun := false
		if userArgs[0] == "--dryrun" {
			dryrun = true
		}

		return RunDockerBuild(ctx, userArgs, state, dryrun)
	})
}
