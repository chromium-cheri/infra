// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"

	"golang.org/x/net/context"
)

// NewCounterMetric returns a new Counter metric with the specified name.
//
// Note that creating multiple metrics with the same name is not allowed, and
// will cause your code to panic. If you want to re-use a metric in multiple
// places, create it once and retain it.
//
// This metric can be attached to an Uploader to have it
func NewCounterMetric(ctx context.Context, name string) metric.Counter {
	const desc = "Upload attempts; status is 'success' or 'failure'"
	return metric.NewCounterIn(ctx, name, desc, nil, field.String("status"))
}

// validateUploaderCounterMetric valiates that a given Counter metric is
// suitable for use in an Uploader.
//
// If the counter is valid, validateUploaderCounterMetric will return nil.
// Otherwise, it will return an error detailing what is wrong.
func validateUploaderCounterMetric(cm metric.Counter) error {
	info := cm.Info()
	switch {
	case len(info.Fields) != 1:
		return errors.Reason("metric must have exactly one field, not %d", len(info.Fields)).Err()
	default:
		return nil
	}
}
