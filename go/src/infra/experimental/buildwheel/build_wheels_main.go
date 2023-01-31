package main

import (
	"context"
	"os"

	"go.chromium.org/luci/common/system/environ"
	"go.chromium.org/luci/logdog/client/butlerlib/bootstrap"
	"go.chromium.org/luci/logdog/client/butlerlib/streamclient"
	"go.chromium.org/luci/luciexe/build"
)

// Entry-point for compiled build-wheels binary.
func main() {

	// TODO: Add build wheels local subdir for local testing
	// Set fake bootstrap.EnvStreamServerPath for local testing.
	// This avoids a 'not bootstrapped' error when bootstrap.GetFromEnv
	// searches for a the env variable to setup a Butler Client.
	ctx := context.Background()

	scfake := streamclient.NewFake()
	defer scfake.Unregister()

	env := environ.New(nil)
	os.Setenv(bootstrap.EnvStreamServerPath, scfake.StreamServerPath())
	os.Setenv(bootstrap.EnvNamespace, "fake")
	ctx = env.SetInCtx(ctx)

	// Start build
	build.Main(nil, nil, nil, func(ctx context.Context, userArgs []string, state *build.State) error {
		return RunDockerBuild(ctx, userArgs, state, true)
	})
}
