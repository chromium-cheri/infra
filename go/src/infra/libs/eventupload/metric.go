// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"

	"golang.org/x/net/context"
)

// NewCounterMetric returns a new Counter metric with the specified name.
//
// This metric can be attached to an Uploader to have it
func NewCounterMetric(ctx context.Context, name string) metric.Counter {
	const desc = "Upload attempts; status is 'success' or 'failure'"
	return metric.NewCounterIn(ctx, name, desc, nil, field.String("status"))
}
