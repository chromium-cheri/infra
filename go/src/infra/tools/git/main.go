// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/retry"
	"github.com/luci/luci-go/common/system/environ"
)

// versionString is the version string for this wrapper.
//
// It is displayed by augmenting Git's "version" subcommand output. It should be
// updated any time a meaningful version difference would be useful to the user.
const versionString = "1.0.0"

// gitWrapperErrorReturnCode is a return code used by the Git wrapper to
// indicate a Git wrapper failure. It is intended to try and distinguish itself
// from an actual Git return code, which tend to start at 1.
const gitWrapperErrorReturnCode = 250

// sentinelGitWrapperEnv is an environment variable that will be added to the
// Git subcommand's environment to notify it that it is running within the Infra
// Git wrapper.
const sentinelGitWrapperEnv = "INFRA_GIT_WRAPPER_ENABLED"

func getPATHWithoutSelf(pathENV string, selfPath string, selfStat os.FileInfo) (string, error) {
	selfBaseName := filepath.Base(selfPath)

	pathComponents := strings.Split(pathENV, string(os.PathListSeparator))
	newPathComponents := make([]string, 0, len(pathComponents))
	for _, comp := range pathComponents {
		selfInComp := filepath.Join(comp, selfBaseName)
		compStat, err := os.Stat(selfInComp)
		switch {
		case err == nil:
			if os.SameFile(selfStat, compStat) {
				// We exist in this PATH component, so skip it.
				continue
			}
			// This PATH component contains something with our base name, but it isn't
			// us, so add it.

		case os.IsNotExist(err):
			// <comp>/<self> does not exist, so we can't exist within it.

		case os.IsPermission(err):
			// Discard this PATH component, since we can't see into it.
			continue

		default:
			// Unexpected "stat" error.
			return "", errors.Annotate(err).Reason("failed to stat PATH entry [%(comp)s]").
				D("comp", comp).
				Err()
		}

		newPathComponents = append(newPathComponents, comp)
	}

	return strings.Join(newPathComponents, string(os.PathListSeparator)), nil
}

func findSystemGit(self string, env environ.Env) (git string, err error) {
	// Stat "self" to ensure that we exist. We will use this later to assert that
	// our system Git is not the same file as self.
	selfStat, err := os.Stat(self)
	if err != nil {
		return "", errors.Annotate(err).Reason("failed to stat self [%(self)s]").
			D("self", self).
			Err()
	}

	origPath, _ := env.Get("PATH")
	strippedPath, err := getPATHWithoutSelf(origPath, self, selfStat)
	if err != nil {
		return "", err
	}

	// Now that we've built a new PATH, install it and find "Git" via LookPath.
	if err = os.Setenv("PATH", strippedPath); err != nil {
		return "", errors.Annotate(err).Reason("failed to set PATH").
			D("path", strippedPath).
			Err()
	}
	defer func() {
		if restoreErr := os.Setenv("PATH", origPath); restoreErr != nil && err == nil {
			err = errors.Annotate(err).Reason("failed to restore PATH").Err()
			return
		}
	}()

	// Use LookPath to identify "git".
	if git, err = exec.LookPath("git"); err != nil {
		return "", errors.Annotate(err).Reason("failed to find system Git").Err()
	}

	// Sanity check: it MUST not be the same file as "self".
	gitStat, err := os.Stat(git)
	if err != nil {
		return "", errors.Annotate(err).Reason("failed to stat system Git [%(git)s]").
			D("git", git).
			Err()
	}
	if os.SameFile(selfStat, gitStat) {
		return "", errors.Reason("system Git [%(git)s] is same as wrapper [%(self)s]").
			D("git", git).
			D("self", self).
			Err()
	}

	return git, nil
}

func mainImpl(c context.Context, argv []string) int {
	env := environ.System()

	// Locate the system Git.
	systemGit, err := findSystemGit(argv[0], env)
	if err != nil {
		logError(err, "failed to locate system Git")
		return gitWrapperErrorReturnCode
	}

	// Add a sentinel environment variable, so any other tooling that also
	// recreates the functionality of this wrapper can self-disable.
	env.Set(sentinelGitWrapperEnv, "1")

	// Construct and execute a managed Git command.
	cmd := GitCommand{
		Git:           systemGit,
		Args:          argv[1:],
		LowSpeedLimit: 1000,
		LowSpeedTime:  5 * time.Minute,
		RetryList:     []*regexp.Regexp{DefaultGitRetryRegexp},
		Retry:         retry.Default,
		Env:           env,
	}
	rc, err := cmd.Run(c)
	if err != nil {
		logError(err, "failed to run Git")
		return gitWrapperErrorReturnCode
	}

	return rc
}

func logError(err error, reason string) {
	if err == nil {
		return
	}

	log.Printf("ERROR: %s", reason)
	rs := errors.RenderStack(err)
	if _, renderErr := rs.DumpTo(os.Stderr); renderErr != nil {
		log.Printf("ERROR: Failed to render error stack: %s", renderErr)
	}
}

func main() {
	os.Exit(mainImpl(context.Background(), os.Args))
}
