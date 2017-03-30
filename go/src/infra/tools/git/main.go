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
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/retry"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/system/filesystem"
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
//
//
// Note that this environment variable is NOT used by the Git wrapper itself. It
// is a message passed to other software in general letting them know that a
// Git wrapper is in effect.
const sentinelGitWrapperEnv = "INFRA_GIT_WRAPPER_ENABLED"

// gitWrapperMaxNesting is the maximium allowed value of the sentinel Git
// wrapper before we outright ragequit. This must be higher than any expected
// Git command nesting, and will be used to avoid unexpected edge cases where
// we don't successfully remove ourselves from PATH and would otherwise
// infinitely loop.
const gitWrapperMaxNesting = 32

// normalizePath normalizes "v", first converting it to an absolute path and
// then evaluating any symlinks in the path.
//
// If normalization fails, the resulting "v" will be as normalized as possible.
func normalizePath(v *string) error {
	// Absolute path.
	if err := filesystem.AbsPath(v); err != nil {
		return err
	}

	// Resolve any symlinks in the path.
	nv, err := filepath.EvalSymlinks(*v)
	if err != nil {
		return errors.Annotate(err).Reason("failed to evaluate symlinks").Err()
	}
	*v = nv
	return nil
}

func checkDirFor(target, origPATH, checkDir string, selfStat os.FileInfo, selfDir string) string {
	// Use LookPath to identify "git".
	//
	// In order to check our specific directory, we will modify the "PATH"
	// environment variable, which LookPath uses, to include only that directory.
	// This is done at a controlled point in the Git wrapper's execution such that
	// the modification and restoration of PATH are safe.
	//
	// Note that tests will have to reproduce this assurance.
	//
	// We use LookPath over custom checking because it implements operating system
	// semantics for identifying an application with a name.
	if err := os.Setenv("PATH", checkDir); err != nil {
		return ""
	}
	defer func() {
		// Restore our original PATH. If this fails, it is irrecoverable.
		if err := os.Setenv("PATH", origPATH); err != nil {
			panic(errors.Annotate(err).Reason("failed to restore PATH").Err())
		}
	}()

	t, err := exec.LookPath(target)
	if err != nil {
		return ""
	}
	if err := normalizePath(&t); err != nil {
		return ""
	}

	// The result MUST not be the same file as "self".
	if selfStat != nil {
		targetStat, err := os.Stat(t)
		if err != nil {
			return ""
		}
		if os.SameFile(selfStat, targetStat) {
			return ""
		}
	}

	// The result MUST not be in the same directory as "self".
	//
	// Since both "selfDir" and "t" are normalized, this check should be
	// sufficient to get around most wonky PATH and symlink issues.
	if filepath.Dir(t) == selfDir {
		return ""
	}

	return t
}

func findSystemGit(self string) (string, error) {
	if err := normalizePath(&self); err != nil {
		log.Printf("WARNING: Failed to normalize self path [%s]: %s", self, err)
	}

	// Stat "self" to ensure that we exist. We will use this later to assert that
	// our system Git is not the same file as self.
	//
	// This may fail if we have been deleted since running. If so, we will skip
	// the SameFile check.
	selfStat, err := os.Stat(self)
	if err != nil {
		log.Printf("WARNING: Failed to stat self [%s]: %s", self, err)
	}

	// Walk through PATH. Our goal is to find the first program named "git" that
	// isn't self. We detect "isn't self" through two standards:
	// - It must not be the same file as "self".
	// - It must not reside in the same directory as "self".
	origPATH := os.Getenv("PATH")
	pathParts := strings.Split(origPATH, string(os.PathListSeparator))
	for _, p := range pathParts {
		if git := checkDirFor("git", origPATH, p, selfStat, filepath.Dir(self)); git != "" {
			return git, nil
		}
	}

	return "", errors.Reason("could not find system Git").
		D("PATH", origPATH).
		Err()
}

func mainImpl(c context.Context, argv []string) int {
	env := environ.System()

	// Locate the system Git.
	systemGit, err := findSystemGit(argv[0])
	if err != nil {
		logError(err, "failed to locate system Git")
		return gitWrapperErrorReturnCode
	}

	// Increment oursentinel environment variable, so any other tooling that also
	// recreates the functionality of this wrapper can self-disable.
	nestLevelStr, _ := env.Get(sentinelGitWrapperEnv)
	nestLevel := 0
	if nestLevelStr != "" {
		var err error
		if nestLevel, err = strconv.Atoi(nestLevelStr); err != nil {
			log.Printf("WARNING: Could not parse ["+sentinelGitWrapperEnv+"] (%q): %s", nestLevelStr, err)
		}
	}
	if nestLevel > gitWrapperMaxNesting {
		log.Fatalf("ERROR: Exceeded max nesting ["+sentinelGitWrapperEnv+"] nesting level (%d > %d); assuming infinite loop.",
			nestLevel, gitWrapperMaxNesting)
	}
	env.Set(sentinelGitWrapperEnv, strconv.Itoa(nestLevel+1))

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
