package main

import (
	"context"
	"os/exec"

	"go.chromium.org/luci/luciexe/build"
)

var props = build.RegisterInputProperty[*InputProps]("")

// Entry-point for compiled build-wheels binary.
func main() {
	build.Main(func(ctx context.Context, userArgs []string, state *build.State) error {
		executor := (func(*exec.Cmd) error)(nil)
		if props.GetInput(ctx).ExperimentalDryrun {
			executor = CreateDryRunExecutor(true)
		}
		return RunDockerBuild(ctx, userArgs, state, executor)
	})
}
