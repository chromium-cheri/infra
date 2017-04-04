// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"log"
	"os"
	"regexp"
	"time"

	"golang.org/x/net/context"

	"infra/tools/git/state"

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

// gitWrapperENV is set for delegate processes both to indicate that they are
// being run within a Git wrapper and to track Git state.State.
const gitWrapperENV = "INFRA_GIT_WRAPPER"

func mainImpl(c context.Context, argv []string, env environ.Env) int {
	// Check if we are being passed a wrapper state.
	var st state.State
	if v, ok := env.Get(gitWrapperENV); ok {
		if err := st.FromENV(v); err != nil {
			log.Printf("WARNING: Failed to decode "+gitWrapperENV+" [%s]: %s", v, err)
		}
	}

	// If we are configured for wrapper checking, exit immediately with a non-zero
	// return value, since we are a wrapper.
	if st.CheckWrapper {
		return 1
	}

	// Locate the system Git.
	self, args := argv[0], argv[1:]
	switch err := filesystem.AbsPath(&self); {
	case err != nil:
		// If we can't identify our own path, we can't check our cached Git path,
		// so invalidate it.
		log.Printf("WARNING: Failed to get absolute path of self [%s]: %s", self, err)
		st.SelfPath = ""
		st.GitPath = ""

	case self != st.SelfPath:
		// The wrapper state either doesn't have a "self" path, or was built by some
		// other wrapper. Invalidate its Git state and update its "self".
		st.GitPath = ""
		st.SelfPath = self
	}

	probe := SystemProbe{
		Target: "git",
	}

	var err error
	if st.GitPath, err = probe.Locate(c, self, st.GitPath, env); err != nil {
		logError(err, "failed to locate system Git")
		return gitWrapperErrorReturnCode
	}

	// Construct and execute a managed Git command.
	cmd := GitCommand{
		State:         st,
		LowSpeedLimit: 1000,
		LowSpeedTime:  5 * time.Minute,
		RetryList:     []*regexp.Regexp{DefaultGitRetryRegexp},
		Retry:         retry.Default,
	}
	rc, err := cmd.Run(c, args, env)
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
	os.Exit(mainImpl(context.Background(), os.Args, environ.System()))
}
