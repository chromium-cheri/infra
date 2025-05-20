// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package driver defines the interface for data drivers.
package driver

import (
	"context"

	"go.chromium.org/infra/fleet_automation_governor/internal/dataframe"
)

// Driver defines the interface for data drivers.
type Driver interface {
	Drive(ctx context.Context, table dataframe.FlatTable) (string, error)
}
