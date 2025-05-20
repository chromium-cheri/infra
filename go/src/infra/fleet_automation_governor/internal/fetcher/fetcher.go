// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fetcher defines an interface for fetching data from a source.
package fetcher

import (
	"context"

	"go.chromium.org/infra/fleet_automation_governor/internal/dataframe"
)

// Fetcher defines an interface for fetching data from a source.
type Fetcher interface {
	Fetch(context.Context) (dataframe.FlatTable, error)
}
