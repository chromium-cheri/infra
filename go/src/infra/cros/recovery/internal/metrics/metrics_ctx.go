// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"

	"infra/cros/recovery/logger"
)

// metricProviderKeyType is a unique type for a context key.
type metricProviderKeyType string

const (
	// metricsProviderKey is key to access to metrics provider from context.
	metricsProviderKey metricProviderKeyType = "recovery_metrics_provider"
)

// WithLogger sets logger to the context.
// If Logger is not provided process will be finished with panic.
func Use(ctx context.Context, provider *MetricsProvider) context.Context {
	if logger == nil {
		panic("logger is not provided")
	}
	return context.WithValue(ctx, loggerKey, logger)
}

// Get logger from context.
func get(ctx context.Context) logger.Logger {
	if log, ok := ctx.Value(loggerKey).(logger.Logger); ok {
		return log
	}
	return nil
}

// Debugf log message at Debugf level.
func Debugf(ctx context.Context, format string, args ...interface{}) {
	if l := get(ctx); l != nil {
		l.Debugf(format, args...)
	}
}

// Infof is like Debug, but logs at Infof level.
func Infof(ctx context.Context, format string, args ...interface{}) {
	if l := get(ctx); l != nil {
		l.Infof(format, args...)
	}
}

// Warningf is like Debug, but logs at Warningf level.
func Warningf(ctx context.Context, format string, args ...interface{}) {
	if l := get(ctx); l != nil {
		l.Warningf(format, args...)
	}
}

// Errorf is like Debug, but logs at Errorf level.
func Errorf(ctx context.Context, format string, args ...interface{}) {
	if l := get(ctx); l != nil {
		l.Errorf(format, args...)
	}
}
