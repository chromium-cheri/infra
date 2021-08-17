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
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// An observation is a measurement associated with an event performed on a DUT.
type Observation struct {
	Name string `json:"name"`
}

// A Constraint is a comparison such as {"_<_", "field", 4}.
type Constraint struct {
	Comparator string
	Field      string
	Value      interface{}
}

// Metrics is a simple interface for logging
// structured events and metrics.
type Metrics interface {
	// RecordAction records an action with observations.
	RecordAction(action *Action, observations ...*Observation) error

	// ListActionsMatching lists all the actions matching a set of constraints, up to
	// a limit on the number of returned actions.
	ListActionsMatching(limit int, constraints ...*Constraint) ([]*Action, error)
}

// metrics is a default Metric implementation that logs all events
// to the logger.
type metrics struct {
	logger Logger
}

// NewMetrics creates a default metric sink.
func NewMetrics(l Logger) Metrics {
	return &metrics{
		logger: l,
	}
}

// RecordActions marshals an action as JSON and logs it at the debug level.
func (m *metrics) RecordAction(action *Action, observations ...*Observation) error {
	a, err := json.MarshalIndent(action, "", "    ")
	if err != nil {
		// TODO(gregorynisbet): Check if action is nil.
		return errors.Annotate(err, "record action %q", action.Name).Err()
	}
	m.logger.Debug("%s\n", string(a))
	for _, ob := range observations {
		o, err := json.MarshalIndent(ob, "", "    ")
		if err != nil {
			// TODO(gregorynisbet): Check if ob is nil.
			return errors.Annotate(err, "record action: recording observation %q", ob.Name).Err()
		}
		m.logger.Debug("%s\n", string(o))
	}
	return nil
}

// ListActionsMatching lists the actions matching
func (m *metrics) ListActionsMatching(limit int, constraints ...*Constraint) ([]*Action, error) {
	return nil, errors.New("list actions matching: not yet implemented")
}
