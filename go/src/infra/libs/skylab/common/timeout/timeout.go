// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package timeout

import (
	"context"
	"time"
)

// contextWithSuppressedDeadline is a context whose Deadline() method is
// suppressed from the parent. The Done method must also be suppressed.
//
// This type is intentionally not exported from timeout. I'm not certain that
// a contextWithSuppressedDeadline is well-behaved in general, so let's only
// expose this kind of context wrapped in an explicit new deadline.
type contextWithSuppressedDeadline struct {
	ctx context.Context
}

// Deadline always returns no deadline.
func (c contextWithSuppressedDeadline) Deadline() (time.Time, bool) {
	var zero time.Time
	return zero, false
}

// Done gives us access to the underlying Done method of the wrapped context.
func (c contextWithSuppressedDeadline) Done() <-chan struct{} {
	return nil
}

// Err give us access to the underlying Err method of the wrap context.
func (c contextWithSuppressedDeadline) Err() error {
	return c.ctx.Err()
}

// Value looks up values in the parent context.
func (c contextWithSuppressedDeadline) Value(key interface{}) interface{} {
	return c.ctx.Value(key)
}

// StrictlyWithDeadline takes a context and produces a new context with a deadline.
// This new deadline overwrites the parent's deadline.
func StrictlyWithDeadline(ctx context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
	wrapped := contextWithSuppressedDeadline{ctx}
	return context.WithDeadline(wrapped, deadline)
}

// StrictlyWithDeadline takes a context and produces a new context with a timeout.
// This new deadline overwrites the parent's timeout.
func StrictlyWithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithDeadline(ctx, time.Now().Add(timeout))
}
