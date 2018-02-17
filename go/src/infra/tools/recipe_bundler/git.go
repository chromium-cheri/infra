// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
)

type gitRepo string

func (g gitRepo) git(ctx context.Context, args ...string) error {
	run := newRunner(ctx, "gitRepo.git", "git", args)
	run.cwd = string(g)
	return run.do()
}

func (g gitRepo) hasCommit(ctx context.Context, commit string) bool {
	return g.git(ctx, "cat-file", "-e", commit+"^{commit}") == nil
}

func (g gitRepo) currentRevision(ctx context.Context) (string, error) {
	logging.Debugf(ctx, "gitRepo.currentRevision")
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "HEAD")
	cmd.Dir = string(g)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (g gitRepo) ensureFetched(ctx context.Context, repoName string, spec fetchSpec) (err error) {
	if !spec.isPinned() || !g.hasCommit(ctx, spec.revision) {
		err = g.git(ctx, "fetch", "https://"+repoName)
	}
	return err
}
