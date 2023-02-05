package main

import (
	"context"

	"go.chromium.org/luci/luciexe/build"
)

// Entry-point for compiled build-wheels binary.
func main() {

	// `InputProps` is a self-defined proto.message with fields that match
	//  your top-level properties. It is populated with the contents of the
	//  build's input.properties inside build.Main
	input := &InputProps{}

	build.Main(input, nil, nil, func(ctx context.Context, userArgs []string, state *build.State) error {
		return RunDockerBuild(ctx, userArgs, state, input.ExperimentalDryrun)
	})
}
