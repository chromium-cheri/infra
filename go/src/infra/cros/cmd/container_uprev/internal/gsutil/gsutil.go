// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package gsutil provides functions to work with gsutil.
package gsutil

import (
	"context"
	"os"
	"os/exec"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// DowloadFile downloads a file from GS by gsutil.
func DowloadFile(ctx context.Context, src, dst string) error {
	logging.Infof(ctx, "Running gsutil cp %q %q...", src, dst)

	cmd := exec.CommandContext(ctx, "gsutil", "cp", src, dst)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	return errors.Annotate(err, "download file: gsutil call failed").Err()
}
