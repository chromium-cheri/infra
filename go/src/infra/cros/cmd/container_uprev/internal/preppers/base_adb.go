// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package preppers contains preppers for configured containers.
package preppers

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/common"
)

// AdbBase implements the prepper for adb-base container.
func AdbBase(ctx context.Context, dir string) error {
	fileNames := []string{
		"gs://chromeos-arc-images/builds/git_udc_release-static_sdk_tools/9594652/aapt",
		"gs://chromeos-arc-images/builds/git_udc_release-static_sdk_tools/9594652/aapt2",
		"gs://chromeos-arc-images/builds/git_udc_release-static_sdk_tools/9594652/adb",
	}
	for _, fn := range fileNames {
		if _, err := common.DownloadGcsFileToLocal(ctx, fn, dir); err != nil {
			return errors.Annotate(err, "prepper: download %q", fn).Err()
		}
	}
	return nil
}
