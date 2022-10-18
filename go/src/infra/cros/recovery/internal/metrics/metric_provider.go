// Copyright 2022 The Chromium OSAuthors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"
	"sync"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/logger"
	"infra/cros/recovery/logger/metrics"
)

// MetricsSaver provide interface to save metrics
type MetricsProvider interface {
	Save(metrics ...*metrics.Action) error
}

type provider struct {
	// That is exclusion from rules when we need remember the contextto avoid other issues.
	c     context.Context
	log   logger.Logger
	mutex sync.Mutex
}

func (p *provider) Save(metrics ...*metrics.Action) error {
	// Set end time if missed.
	// Set status to fail if missed
	// evrify other fields
	defer p.mutex.Unlock()
	p.mutex.Lock()
	for _, m := range metrics {
		p.log.Infof("Try to save%#v", m)
	}
	return errors.Reason("save: method is not implemented").Err()
}

func NewProvide(ctx context.Context, log logger.Logger) (MetricsProvider, error) {
	return &provider{
		c:   ctx,
		log: log,
	}, nil
}
