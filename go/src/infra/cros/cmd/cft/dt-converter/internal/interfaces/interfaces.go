// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package interfaces

import (
	"context"
)

//
// mockgen -source=internal/interfaces/interfaces.go -destination internal/mocks/interfaces.go -package mocks

// Runner interface for different commands.
type Runner interface {
	Run(context.Context) error
}
