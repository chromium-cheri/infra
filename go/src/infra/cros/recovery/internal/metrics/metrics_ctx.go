// Copyright 2022 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"
)

// metricProviderKeyType is a unique type for a context key.
type metricProviderKeyType string

const (
	// metricsProviderKey is key to access to metrics provider from context.
	metricsProviderKey metricProviderKeyType = "recovery_metrics_provider"
)

func UseProvider(ctx context.Context, provider MetricsProvider) context.Context {
	if provider == nil {
		panic("provider is not provided")
	}
	return context.WithValue(ctx, metricsProviderKey, provider)
}

// Get logger from context.
func GetProvider(ctx context.Context) MetricsProvider {
	if log, ok := ctx.Value(metricsProviderKey).(MetricsProvider); ok {
		return log
	}
	return nil
}
