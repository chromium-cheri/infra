// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import (
	"encoding/json"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/logger/metricsink"
)

// Metrics is a simple interface for logging
// structured events and metrics.
type Metrics interface {
	// TODO(gregorynisbet): Add more functionality to the metrics API.
	RecordAction(action *metricsink.Action) error
}

// metrics is a default MetricSink implementation that logs all events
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
func (s *metrics) RecordAction(action *metricsink.Action) error {
	a, err := json.MarshalIndent(action, "", "    ")
	if err != nil {
		return errors.Annotate(err, "record action").Err()
	}
	s.logger.Debug("%s\n", string(a))
	return nil
}
