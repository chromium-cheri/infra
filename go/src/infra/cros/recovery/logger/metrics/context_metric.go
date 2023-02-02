// Copyright 2023 The Chromium OS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"
)

// defaultMetricActionKeyType is a unique type for a context key.
type defaultMetricActionKeyType string

const (
	deafultMetricActionKey defaultMetricActionKeyType = "default_metric_action"
)

// With sets metrics to the context.
// If Logger is not provided process will be finished with panic.
func WithAction(ctx context.Context, action *Action) context.Context {
	if action == nil {
		panic("metric is not provided")
	}
	return context.WithValue(ctx, deafultMetricActionKey, action)
}

// GetDefaultAction returns default action from context.
func GetDefaultAction(ctx context.Context) *Action {
	if v, ok := ctx.Value(deafultMetricActionKey).(*Action); ok {
		return v
	}
	return nil
}
