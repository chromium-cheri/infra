// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package querygs

import (
	"fmt"
	"strings"

	"go.chromium.org/luci/common/gcloud/gs"
)

// validateFaft validates the remote FAFT entry to make sure
// that a firmware bundle actually exists there.
//
// See b:241150358 for an example of this issue happening.
// See b:241155320 for more information about this change itself.
func (r *Reader) validateFaft(faftVersion string) (string, error) {
	if faftVersion == "" {
		return "", fmt.Errorf("version cannot be empty")
	}
	if strings.HasPrefix(faftVersion, "gs://") {
		return "", fmt.Errorf("faft version is not expected to be complete gs path %q", faftVersion)
	}
	remotePath := gs.Path(fmt.Sprintf("gs://chromeos-image-archive/%s", faftVersion))
	err := (r.exst)(remotePath)
	return string(remotePath), fmt.Errorf("validate faft: %s", err)
}
