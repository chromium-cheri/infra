// Copyright 2016 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
)

var validRevisionRe = regexp.MustCompile("^([a-z0-9]{40}|HEAD|refs/.+)$")
var commitHashRe = regexp.MustCompile("^[a-z0-9]{40}$")

// checkoutRepository checks out repository at revision to workdir.
// If checkoutDir is a non-empty dir and not a Git repository, return an error.
func checkoutRepository(c context.Context, checkoutDir, repoURL, revision string) (string, error) {
	if !validRevisionRe.MatchString(revision) {
		return "", errors.Reason("invalid revision %q", revision).Err()
	}

	// Ensure checkoutDir either does not exist, empty or a valid Git repo.
	switch _, err := os.Stat(checkoutDir); {
	case os.IsNotExist(err):
		// Checkout dir does not exist.
		if err := ensureDir(checkoutDir); err != nil {
			return "", errors.Annotate(err, "could not create directory %q", checkoutDir).Err()
		}

	case err != nil:
		return "", errors.Annotate(err, "could not stat checkout dir %q", checkoutDir).Err()

	default:
		if _, err := gitGetRevision(c, checkoutDir); err != nil {
			if _, ok := errors.Unwrap(err).(*exec.ExitError); !ok {
				return "", errors.Annotate(err, "git-rev-parse failed in %q", checkoutDir).Err()
			}

			// This is not a Git repo. Is it empty?
			if hasFiles, err := dirHasFiles(checkoutDir); err != nil {
				return "", errors.Annotate(err, "could not read dir %q", checkoutDir).Err()
			} else if hasFiles {
				return "", inputError("workdir %q is a non-git non-empty directory", checkoutDir)
			}
		}
	}

	// checkoutDir directory exists.

	// git-init is safe to run on an existing repo.
	if _, err := runGit(c, checkoutDir, "init"); err != nil {
		return "", err
	}

	var fetchRef, checkoutRef string
	if commitHashRe.MatchString(revision) {
		// Typically we cannot fetch a commit, so we assume that it is in the
		// history of the remote HEAD.
		fetchRef = "HEAD"
		checkoutRef = revision
	} else {
		fetchRef = revision
		checkoutRef = "FETCH_HEAD"
	}

	logging.Infof(c, "fetching repository %q, ref %q...", repoURL, fetchRef)
	if _, err := runGit(c, checkoutDir, "fetch", repoURL, fetchRef); err != nil {
		return "", errors.Annotate(err, "could not fetch").Err()
	}
	if _, err := runGit(c, checkoutDir, "checkout", "-q", "-f", checkoutRef); err != nil {
		return "", errors.Annotate(err, "could not checkout %q", checkoutRef).Err()
	}

	// Fetch the final Git revision.
	revision, err := gitGetRevision(c, checkoutDir)
	if err != nil {
		return "", errors.Annotate(err, "failed to get checkout revision").Err()
	}
	return revision, err
}

// git returns an *exec.Cmd for a git command, with Stderr redirected.
func git(ctx context.Context, workDir string, args ...string) *exec.Cmd {
	// Make the tests independent of user/bot configuration.
	newArgs := append([]string{
		"-c", "user.email=kitchen_test@example.com",
		"-c", "user.name=kitchen_test",
	}, args...)

	cmd := exec.CommandContext(ctx, "git", newArgs...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	cmd.Stderr = os.Stderr
	return cmd
}

// gitRevParse runs "git rev-parse HEAD" in the target directory and returns the
// revision
func gitGetRevision(c context.Context, gitDir string) (string, error) {
	// checkoutDir exists. Is it a valid Git repo?
	out, err := runGit(c, gitDir, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}

	return string(bytes.TrimSpace(out)), nil
}

// runGit prints the git command, runs it, redirects Stdout and Stderr and returns an error.
func runGit(c context.Context, workDir string, args ...string) ([]byte, error) {
	cmd := git(c, workDir, args...)
	renderedWorkDir := workDir
	if workDir != "" {
		if absWorkDir, err := filepath.Abs(workDir); err == nil {
			renderedWorkDir = absWorkDir
		}
	}
	logging.Infof(c, "%s$ %s\n", renderedWorkDir, strings.Join(cmd.Args, " "))

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create STDOUT pipe").Err()
	}

	if err := cmd.Start(); err != nil {
		return nil, errors.Annotate(err, "failed to start %q", cmd.Args).Err()
	}

	// Tee STDOUT, buffering it in-memory so we can return it. This must complete
	// before we call "Wait" (see os/exec).
	var buf bytes.Buffer
	tr := io.TeeReader(stdoutPipe, &buf)
	if _, err := io.Copy(os.Stdout, tr); err != nil {
		return nil, errors.Annotate(err, "failed to forward STDOUT").Err()
	}

	if err := cmd.Wait(); err != nil {
		return nil, errors.Annotate(err, "failed to wait %q", cmd.Args).Err()
	}
	return buf.Bytes(), nil
}
