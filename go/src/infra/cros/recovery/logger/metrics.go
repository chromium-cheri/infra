// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import (
	"encoding/json"

	"go.chromium.org/luci/common/errors"
)

// An action is an event performed on a DUT.
type Action struct {
	Name         string         `json:"name"`
	Kind         string         `json:"kind"`
	Observations []*Observation `json:"observations"`
}

// An observation is a measurement associated with an event performed on a DUT.
type Observation struct {
	Name string `json:"name"`
}

// A Query is a collection of time-bounded search criteria for actions on DUTs.
type Query struct {
	StartTime int64
	StopTime  int64
	Name      string
	Kind      string
	Limit     int
}

// Metrics is a simple interface for logging
// structured events and metrics.
type Metrics interface {
	// Record records an action with observations.
	Record(action *Action) error

	// Search lists all the actions matching a set of constraints, up to
	// a limit on the number of returned actions.
	Search(q *Query) ([]*Action, error)
}
