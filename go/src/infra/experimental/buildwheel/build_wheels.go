package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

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

	stdoutLog := step.Log("stdout")
	stderrLog := step.Log("stderr")

	if !dryRun {
		dockerBuildCmd.Stdout = stdoutLog
		dockerBuildCmd.Stderr = stderrLog
		err = dockerBuildCmd.Run()
	} else {
		cmdStr := fmt.Sprintf("dryrun mode for command: %v", compileCmdStr(dockerBuildCmd.Args))
		stdoutLog.Write([]byte(fmt.Sprintf("stdout %v", cmdStr)))
		stderrLog.Write([]byte(fmt.Sprintf("stderr %v", cmdStr)))
	}

	return err
}

func compileCmdStr(args []string) string {
	var sb strings.Builder

	for _, arg := range args {
		sb.WriteString(fmt.Sprintf("%v ", arg))
	}

	return sb.String()
}

func removeFlag(flag string, userArgs []string) []string {
	for i, value := range userArgs {
		if value == flag {
			return append(userArgs[:i], userArgs[i+1:]...)
		}
	}
	return userArgs
}
