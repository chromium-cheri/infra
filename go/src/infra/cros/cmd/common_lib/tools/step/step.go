// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package step adds some utils for working with LUCI step objects.
package step

import (
	"context"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

func AddToLog(ctx context.Context, step *build.Step, title string, data []byte) {
	_, err := step.Log(title).Write(data)
	if err != nil {
		logging.Infof(ctx, "error during writing to log `%s`: %s", title, err.Error())
	}
}
