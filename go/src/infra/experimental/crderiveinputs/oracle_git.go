// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/exec"
)

func (o *Oracle) gitRun(args ...string) error {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitpath
	if err := c.Run(); err != nil {
		return errors.Annotate(err, "Oracle.runGit(%q)", args).Err()
	}
	return nil
}

func (o *Oracle) gitOutput(args ...string) (string, error) {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitpath
	out, err := c.Output()
	if err != nil {
		return "", errors.Annotate(err, "Oracle.gitOutput(%q)", args).Err()
	}
	return string(out), err
}

func (o *Oracle) gitCatblob(repo, commit, path string) (string, error) {
	// try the fast path first
	ret, err := o.gitOutput("cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
	if err != nil {
		// we either need to fetch it, or this blob just doesn't exist
		if !o.commitsFetched.Has(commit) {
			Logger.Infof("SLOW!!! - Fetching %s %s", repo, commit)
			if err := o.gitRun("fetch", repo, "--depth=1", "--filter=blob:none", commit); err != nil {
				return "", err
			}
			o.commitsFetched.Add(commit)
			ret, err = o.gitOutput("cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
		}
	}
	return ret, err
}
