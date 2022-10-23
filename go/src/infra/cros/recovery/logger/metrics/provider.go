// Copyright 2022 The Chromium OSAuthors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/logger"
)

// MetricsSaver provide interface to save metrics
type MetricsProvider interface {
	Save(metrics ...*Action) error
}

// Local implementation of MetricsProvider to save metrics
type provider struct {
	// original context as action's context can have deadline or canceled.
	c       context.Context
	log     logger.Logger
	metrics Metrics
}

// Save saves metrics by a provider.
func (p *provider) Save(metrics ...*Action) error {
	var errs []error
	p.log.Infof("Try to save %d metrics.", len(metrics))
	for _, m := range metrics {
		if err := p.metrics.Create(p.c, m); err != nil {
			p.log.Debugf("Metric %#v fail to be created: %s", m, err)
		}
	}
	if len(errs) > 0 {
		return errors.Annotate(errors.MultiError(errs), "save metrics").Err()
	}
	return nil
}

// NewProvide creates a new metric provider to save metrics with cached context.
func NewProvide(ctx context.Context, metrics Metrics, log logger.Logger) (MetricsProvider, error) {
	return &provider{
		c:       ctx,
		log:     log,
		metrics: metrics,
	}, nil
}
