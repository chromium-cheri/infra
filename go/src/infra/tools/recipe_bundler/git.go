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

type gitRepo struct {
	localPath  string
	remoteRepo string
}

func (g *gitRepo) git(ctx context.Context, args ...string) error {
	run := newRunner(ctx, "gitRepo.git", "git", args)
	run.cwd = g.localPath
	return run.do()
}

func (g *gitRepo) gitQuiet(ctx context.Context, args ...string) error {
	run := newRunner(ctx, "gitRepo.git", "git", args)
	run.cwd = g.localPath
	run.suppressFail = true
	return run.do()
}

func (g *gitRepo) hasCommit(ctx context.Context, commit string) bool {
	return g.gitQuiet(ctx, "cat-file", "-e", commit+"^{commit}") == nil
}

func (g *gitRepo) currentRevision(ctx context.Context) (string, error) {
	logging.Debugf(ctx, "gitRepo.currentRevision")
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "HEAD")
	cmd.Dir = g.localPath
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// resolveHEAD resolves any symbolic ref to a concrete ref.
func (g *gitRepo) resolveRef(ctx context.Context, ref string) (string, error) {
	logging.Debugf(ctx, "gitRepo.resolveRef")
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--symref", "https://"+g.remoteRepo, ref)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	// output looks like:
	//   ref: refs/heads/master\tHEAD
	//   548df237a6411a7de965ce12544cf481931b8028\tHEAD
	for _, line := range strings.Split(string(out), "\n") {
		logging.Debugf(ctx, "parsing: %q", line)
		toks := strings.SplitN(line, "\t", 2)
		if len(toks) != 2 {
			logging.Debugf(ctx, "skipping line without tab")
			continue
		}
		if toks[1] != ref {
			logging.Debugf(ctx, "skipping line without HEAD")
			continue
		}
		if !strings.HasPrefix(toks[0], "ref: ") {
			logging.Debugf(ctx, "skipping non-ref line")
			continue
		}
		return strings.TrimPrefix(toks[0], "ref: "), nil
	}
	return ref, nil
}

func (g *gitRepo) ensureFetched(ctx context.Context, spec fetchSpec) (err error) {
	if !spec.isPinned() || !g.hasCommit(ctx, spec.revision) {
		err = g.git(ctx, "fetch", "https://"+g.remoteRepo)
	}
	return err
}
