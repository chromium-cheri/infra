// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package interfaces

import (
	"context"
)

// Runner interface for different commands.
type Runner interface {
	Run(context.Context) error
}
