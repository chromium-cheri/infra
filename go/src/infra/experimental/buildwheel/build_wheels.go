package main

import (
	"context"
	"os/exec"

	"go.chromium.org/luci/luciexe/build"
)

func RunDockerBuild(ctx context.Context, userArgs []string, state *build.State, dryRun bool) error {

	step, ctx := build.StartStep(ctx, "dockerbuild")
	var err error
	defer func() { step.End(err) }()

	// TODO: Add execution details log
	// Example: https://logs.chromium.org/logs/infra-internal/buildbucket/cr-buildbucket/8795032547863921041/+/u/gclient_verify/execution_details

	dockerBuildCmd := exec.Command("vpython3", "-m", "infra.tools.dockerbuild")

	// Process arguments for local build test
	userArgs = removeFlag("--upload", userArgs)
	userArgs = append(userArgs, "--wheel", "attrs-21.4.0")

	for _, arg := range userArgs {
		dockerBuildCmd.Args = append(dockerBuildCmd.Args, arg)
	}

	stdoutLog := step.Log("stdout TEST")
	stderrLog := step.Log("stderr TEST")
	dockerBuildCmd.Stdout = stdoutLog
	dockerBuildCmd.Stderr = stderrLog

	// TODO: When running recipe locally - this log out doesn't degrade to recipe steps output
	// dockerBuildCmd.Stdout = os.Stdout
	// dockerBuildCmd.Stderr = os.Stderr
	if !dryRun {
		err = dockerBuildCmd.Run()
	}
	return err
}

func removeFlag(flag string, userArgs []string) []string {
	for i, value := range userArgs {
		if value == flag {
			return append(userArgs[:i], userArgs[i+1:]...)
		}
	}
	return userArgs
}
