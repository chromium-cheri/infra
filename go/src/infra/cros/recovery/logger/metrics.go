// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(gregorynisbet): Consider extracting metrics-related information to a metrics package if
// the logger package grows too large.
package logger

import (
	"context"
	"encoding/json"

	"go.chromium.org/luci/common/errors"
)

// Status is the status of an action.
type Status int

const (
	// StatusUnspecified is an unknown status.
	StatusUnspecified Status = iota
	// Success represents a successful action.
	Success
	// Fail represents a failed action.
	Fail
)

// A ValueType is the type of an observation, such as a number or a string.
type ValueType int

const (
	// ValueTypeUnspecified is an unknown value type.
	ValueTypeUnspecified ValueType = iota
	// String represents a string-valued measurement.
	String
	// Number represents a real-valued measurement.
	Number
)

// Ordering controls how the records returned by a query are ordered.
type Ordering int

const (
	// OrderingUnspecified imposes no constraints on the order within the result set.
	OrderingUnspecified Ordering = iota
	// TimeAscendings orders fields in ascending order based on time.
	TimeAscending
	// TimeDescending orders fields in descending order based on time.
	TimeDescending
)

// An action is an event performed on a DUT.
type Action struct {
	// Name is the unique name of the action.
	Name string
	// Kind is a coarse-grained type of observation e.g. "ssh".
	Kind string
	// SwarmingTaskID is the ID of the associated swarming task.
	SwarmingTaskID string
	// AssetTag is the asset tag of the DUT that the observation is recorded for.
	AssetTag string
	// StartTime is when the event started.
	StartTime int64
	// StopTime is when the event ended.
	StopTime int64
	// Status is whether the event was successful, failed, or unknown.
	Status Status
	// FailReason is an error message with information descriping the failure.
	FailReason string
	// Observations are the observations associated with the current observation.
	Observations []*Observation
}

// An observation is a measurement associated with an event performed on a DUT.
type Observation struct {
	// Name is the unique name of the observation.
	Name string
	// MetricKind is the metric kind (e.g. battery percentage).
	MetricKind string
	// ValueType is the type of value (e.g. String).
	ValueType ValueType
	// Value is the value itself.
	Value string
}

// A Query is a collection of time-bounded search criteria for actions on DUTs.
type Query struct {
	StartTime int64
	StopTime  int64
	Name      string
	AssetTag  string
	Kind      string
	Limit     int
	Token     string
	Ordering  Ordering
}

// NewLastRecordQuery returns a query for the last record of a given kind for the asset in question.
func NewLastRecordQuery(assetTag string, kind string) *Query {
	return &Query{
		AssetTag: assetTag,
		Kind:     kind,
		Ordering: TimeDescending,
		Limit:    1,
	}
}

// NewLastRecordBeforeTimeQuery returns a query for the last record before the stop time of a given kind
// for the asset in question.
func NewLastRecordBeforeTimeQuery(assetTag string, kind string, stopTime int64) *Query {
	return &Query{
		AssetTag: assetTag,
		Kind:     kind,
		Ordering: TimeDescending,
		Limit:    1,
		StopTime: stopTime,
	}
}

// ListActionsInRangeQuery lists the actions for a given asset and given range in order.
func ListActionsInRangeQuery(assetTag string, kind string, startTime int64, stopTime int64, token string) *Query {
	return &Query{
		AssetTag:  assetTag,
		Kind:      kind,
		StartTime: startTime,
		StopTime:  stopTime,
		Token:     token,
	}
}

// A QueryResult is the result of running a query.
type QueryResult struct {
	ResultSet []*Action
	Token     string
}

// Metrics is a simple interface for logging
// structured events and metrics.
type Metrics interface {
	// Record records an action with observations.
	Record(ctx context.Context, action *Action) (*Action, error)

	// Search lists all the actions matching a set of constraints, up to
	// a limit on the number of returned actions.
	Search(ctx context.Context, q *Query) (*QueryResult, error)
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
func (m *metrics) Record(ctx context.Context, action *Action) (*Action, error) {
	a, err := json.MarshalIndent(action, "", "    ")
	if err != nil {
		// TODO(gregorynisbet): Check if action is nil.
		return nil, errors.Annotate(err, "record action %q", action.Name).Err()
	}
	m.logger.Debug("%s\n", string(a))
	return action, nil
}

// Search lists the actions matching a given criterion.
func (m *metrics) Search(ctx context.Context, q *Query) (*QueryResult, error) {
	return nil, errors.New("list actions matching: not yet implemented")
}
