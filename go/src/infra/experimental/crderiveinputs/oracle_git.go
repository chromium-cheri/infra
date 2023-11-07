// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/exec"
)

func (o *Oracle) gitDir(repo string) string {
	if strings.Contains(repo, ".googlesource.com") && strings.HasSuffix(repo, ".git") {
		Logger.Warningf("trimming '.git' off of %q", repo)
		repo = repo[:len(repo)-len(".git")]
	}

	key := sha1.Sum([]byte(repo))
	// We prefix the hash with the repo name to make tab completion and `ls` a bit
	// nicer when poking around the cache state.
	path := filepath.Join(o.gitpath, path.Base(repo)+"-"+hex.EncodeToString(key[:]))
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(path, 0700); err != nil {
			panic(err)
		}
		c := exec.CommandContext(o.ctx, "git", "-C", path, "init", "--bare")
		if err := c.Run(); err != nil {
			panic(errors.Annotate(err, "Oracle.gitDir(%q)", repo).Err())
		}
	}
	return path
}

func (o *Oracle) gitRun(repo string, args ...string) error {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitDir(repo)
	if err := c.Run(); err != nil {
		return errors.Annotate(err, "Oracle.runGit(%q, %q)", repo, args).Err()
	}
	return nil
}

func (o *Oracle) gitOutput(repo string, args ...string) (string, error) {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitDir(repo)
	out, err := c.Output()
	if err != nil {
		return "", errors.Annotate(err, "Oracle.gitOutput(%q, %q)", repo, args).Err()
	}
	return string(out), err
}

func (o *Oracle) gitCatblob(repo, commit, path string) (string, error) {
	// try the fast path first
	ret, err := o.gitOutput(repo, "cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
	if err != nil {
		// we either need to fetch it, or this blob just doesn't exist
		o.commitsFetchedMu.RLock()
		hasCommit := o.commitsFetched.Has(commit)
		o.commitsFetchedMu.RUnlock()

		if !hasCommit {
			Logger.Infof("SLOW!!! - Fetching %s %s", repo, commit)
			if err := o.gitRun(repo, "fetch", repo, "--depth=1", "--filter=blob:none", commit); err != nil {
				return "", err
			}
			o.commitsFetchedMu.Lock()
			o.commitsFetched.Add(commit)
			o.commitsFetchedMu.Unlock()
			ret, err = o.gitOutput(repo, "cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
		}
	}
	return ret, err
}
