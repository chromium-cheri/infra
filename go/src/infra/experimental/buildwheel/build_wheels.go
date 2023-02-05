package main

import (
	"context"
	"fmt"
	"os/exec"

	"go.chromium.org/luci/luciexe/build"
)

func RunDockerBuild(ctx context.Context, userArgs []string, state *build.State, dryRun bool) error {

	step, ctx := build.StartStep(ctx, "dockerbuild")
	var err error
	defer func() { step.End(err) }()

	// TODO (ranijiang): Add execution details log
	// Example: https://logs.chromium.org/logs/infra-internal/buildbucket/cr-buildbucket/8795032547863921041/+/u/gclient_verify/execution_details

	dockerBuildCmd := exec.Command("vpython3", "-m", "infra.tools.dockerbuild")
	for _, arg := range userArgs {
		dockerBuildCmd.Args = append(dockerBuildCmd.Args, arg)
	}

	stdoutLog := step.Log("stdout")
	stderrLog := step.Log("stderr")

	if !dryRun {
		dockerBuildCmd.Stdout = stdoutLog
		dockerBuildCmd.Stderr = stderrLog
		err = dockerBuildCmd.Run()
	} else {
		cmdStr := fmt.Sprintf("dryrun mode for command: %v", dockerBuildCmd.Args)
		stdoutLog.Write([]byte(fmt.Sprintf("stdout %v", cmdStr)))
		stderrLog.Write([]byte(fmt.Sprintf("stderr %v", cmdStr)))
	}

	return err
}
