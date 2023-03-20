// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"go.chromium.org/luci/common/errors"
)

// RemoveRecoveries removes recovery actions.
func RemoveRecoveries(_ *Configuration) (*Configuration, error) {
	return nil, errors.Reason("not yet implemented").Err()
}
