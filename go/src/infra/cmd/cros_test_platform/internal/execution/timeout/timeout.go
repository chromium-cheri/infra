// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package timeout

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"
)

var errorTag = errors.BoolTag{Key: errors.NewTagKey("this error occurred because of timeout")}

// AddTag decorates an error with a tag understood by IsTimeoutError.
func AddTag(err error) error {
	return errorTag.Apply(err)
}

// AddTagIfPastDeadline decorates an error with a tag understood by
// IsTimeoutError if the deadline has passed.
func AddTagIfPastDeadline(ctx context.Context, now time.Time, err error) error {
	deadline, ok := ctx.Deadline()
	if ok && now.After(deadline) {
		return AddTag(err)
	}
	return err
}

// IsTimeoutError returns true iff the error has a timeout tag.
func IsTimeoutError(err error) bool {
	return errorTag.In(err)
}
