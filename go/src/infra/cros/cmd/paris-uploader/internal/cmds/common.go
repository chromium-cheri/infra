// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"context"

	"go.chromium.org/luci/common/errors"
)

type uploadParams struct {
	path string
	gs   string
}

func upload(ctx context.Context, params *uploadParams) error {
	if params == nil {
		return errors.Reason("upload method in common,go: params cannot be nil").Err()
	}
}
