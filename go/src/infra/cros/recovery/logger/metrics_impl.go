// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// The metrics implementation inside the logger package is a default implementation
// of the Metrics interface. It will never talk to external services.
// It is intended only for local development.
package logger

import (
	"context"
	"encoding/json"
	"fmt"

	"go.chromium.org/luci/common/errors"
)

// metrics is a default Metric implementation that logs all events
// to the logger.
type metrics struct {
	logger Logger
}

// NewLogMetrics creates a default metric sink.
func NewLogMetrics(l Logger) Metrics {
	return &metrics{
		logger: l,
	}
}

// Create marshals an action as JSON and logs it at the debug level.
// TODO(gregorynisbet): Consider alternate strategies for the token.
func (m *metrics) Create(ctx context.Context, action *Action) (*ActionWriteResult, error) {
	a, err := json.MarshalIndent(action, "", "    ")
	if err != nil {
		// TODO(gregorynisbet): Check if action is nil.
		return nil, errors.Annotate(err, "record action for asset %q", action.AssetTag).Err()
	}
	m.logger.Debug("Create action %q: %s\n", action.ActionKind, string(a))
	return &ActionWriteResult{
		Action:     action,
		ActionName: "",
	}, nil
}

// Update marshals an action as JSON and logs it at the debug level.
// TODO(gregorynisbet): Consider replacing the default implementation with an in-memory implementation of Karte.
func (m *metrics) Update(ctx context.Context, res *ActionWriteResult) (*ActionWriteResult, error) {
	if res == nil {
		return nil, fmt.Errorf("action write result cannot be nil")
	}
	a, err := json.MarshalIndent(res.Action, "", "    ")
	if err != nil {
		// TODO(gregorynisbet): Check if action is nil.
		return nil, errors.Annotate(err, "record action for asset %q", res.Action.AssetTag).Err()
	}
	m.logger.Debug("Update action %q: %s\n", res.Action.ActionKind, string(a))
	return nil, errors.Reason("not implemented").Err()
}

// Search lists the actions matching a given criterion.
func (m *metrics) Search(ctx context.Context, q *Query) (*QueryResult, error) {
	return nil, errors.New("list actions matching: not yet implemented")
}
