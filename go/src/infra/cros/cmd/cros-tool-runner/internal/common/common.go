// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"bytes"
	"context"
	"log"
	"os/exec"
	"time"

	"go.chromium.org/luci/common/errors"
)

// RunWithTimeout runs command with timeout limit.
func RunWithTimeout(ctx context.Context, cmd *exec.Cmd, timeout time.Duration, block bool) (stdout string, stderr string, err error) {
	newCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cw := make(chan error, 1)
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	defer func() {
		stdout = so.String()
		stderr = se.String()
	}()

	log.Printf("Run cmd: %s", cmd)
	if block {
		cw <- cmd.Run()
	} else {
		cw <- cmd.Start()
	}

	select {
	case e := <-cw:
		log.Printf("Command failed with error: %s", cmd)
		err = errors.Annotate(e, "run with timeout %s", timeout).Err()
		return
	case <-newCtx.Done():
		log.Printf("Command timed out: %s", cmd)
		err = errors.Reason("run with timeout %s: excited timeout", timeout).Err()
		return
	}
}
