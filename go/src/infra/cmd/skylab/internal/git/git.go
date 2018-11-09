// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package git wraps Git commands with some common handling used by
// the Skylab command line tool.
package git

import (
	"fmt"
	"os"
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

type CloneOption struct {
	Depth int
}

func Clone(repo, dir string, o CloneOption) error {
	args := []string{"clone"}
	if o.Depth != 0 {
		args = append(args, "--depth", fmt.Sprintf("%d", o.Depth))
	}
	args = append(args, "--", repo, dir)
	c := exec.Command("git", args...)
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return errors.Annotate(err, "error cloning repo %s to %s", repo, dir).Err()
	}
	return nil
}
