// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Metricsink is a collection of simple struct types that can be used by services
// or libraries that depend on Karte to avoid depending on the RPC interface directly.
//
// The motivating use case for this is the recovery lib.
// See infra/cros/recovery/logger/metric_sink.go for details.

package metricsink

// An action represents an event that was intentionally performed on a DUT.
type Action struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}
