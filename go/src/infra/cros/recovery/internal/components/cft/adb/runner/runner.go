// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package runner

import (
	"bytes"
	"context"
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/mh"
	"infra/cros/recovery/internal/log"
)

type result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int32
}

func (r *result) GetStderr() []byte {
	return r.Stderr
}

func (r *result) GetStdout() []byte {
	return r.Stdout
}

func (r *result) GetExitCode() int32 {
	return r.ExitCode
}

// Path to ADB to use when run adb commands.
var adbPath = "adb"

func init() {
	if mh.IsMH() {
		adbPath = mh.ADBPath
	}
}

// Run runs blocking command by ADB.
// Do not use for non-blocking commands (like: logcat).
func Run(ctx context.Context, args ...string) (*result, error) {
	if len(args) == 0 {
		return nil, errors.Reason("exec: command is not provided").Err()
	}
	fullCommand := adbPath + " " + strings.Join(args, " ")
	log.Debugf(ctx, "Running command: %q", fullCommand)
	cmd := exec.CommandContext(ctx, adbPath, args...)
	var outB bytes.Buffer
	var errB bytes.Buffer
	cmd.Stdout = &outB
	cmd.Stderr = &errB
	// We always convert error to exit code.
	// Return an error only if issue in code.
	err := cmd.Run()
	res := &result{
		Stdout:   outB.Bytes(),
		Stderr:   errB.Bytes(),
		ExitCode: 0,
	}
	if err != nil {
		res.ExitCode = 1
		res.Stderr = []byte(err.Error())
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = int32(exitErr.ExitCode())
		}
	}
	log.Debugf(ctx, "ADB stdout: %s", string(res.Stdout))
	log.Debugf(ctx, "ADB stderr: %s", string(res.Stderr))
	log.Debugf(ctx, "ADB exit-code: %s", res.ExitCode)
	return res, nil
}
