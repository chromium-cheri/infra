// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
)

// Get returns the configuration object for Karte out of
// the current context, or nil if it was not found.
func Get(ctx context.Context) *Config {
	return nil
}
