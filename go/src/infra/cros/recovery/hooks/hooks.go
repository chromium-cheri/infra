// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hooks

import "context"

// beforeHookKeyType is an opaque type.
type beforeHookKeyType string

// afterHookKeyType is an opaque type.
type afterHookKeyType string

// beforeHookKey is an unforgeable key for use in contexts.
const beforeHookKey = beforeHookKeyType("before hook key")

// afterHookKey is an unforgeable key for use in contexts.
const afterHookKey = afterHookKeyType("after hook key")

// Hook is the type of a single hook. This is an opportunity for something
// like a debugger to exert control over recoverylib.
type Hook interface {
	Call(ctx context.Context, actionName string) string
}

// cbHook is a simple callback hook.
type cbHook struct {
	fn func(ctx context.Context, actionName string) string
}

// Call calls the function stored inside the callback hook.
func (c *cbHook) Call(ctx context.Context, actionName string) string {
	return c.fn(ctx, actionName)
}

// NewHook creates a new hook that is either an empty hook or a callback hook.
func NewHook(fn func(ctx context.Context, actionName string) string) Hook {
	if fn == nil {
		// Safely do nothing in the event of a nil function.
		return doNothing{}
	}
	return &cbHook{fn: fn}
}

// doNothing is an empty struct that always successfully does nothing.
type doNothing struct{}

// Call returns "", indicating that recoverylib should proceed as it otherwise would.
func (_ doNothing) Call(_ context.Context, _ string) string {
	return ""
}

// GetBeforeHook grabs a before hook out of the context.
func GetBeforeHook(ctx context.Context) Hook {
	hook := ctx.Value(beforeHookKey)
	if hook == nil {
		return doNothing{}
	}
	h, ok := hook.(Hook)
	if !ok {
		panic("impossible")
	}
	return h
}

// GetAfterHook grabs an after hook out of the context.
func GetAfterHook(ctx context.Context) Hook {
	hook := ctx.Value(afterHookKey)
	if hook == nil {
		return doNothing{}
	}
	h, ok := hook.(Hook)
	if !ok {
		panic("impossible")
	}
	return h
}

// UseBeforeHook attaches a hook to the context.
func UseBeforeHook(ctx context.Context, hook Hook) context.Context {
	return context.WithValue(ctx, beforeHookKey, hook)
}

// UseAfterHook attaches a hook to the context.
func UseAfterHook(ctx context.Context, hook Hook) context.Context {
	return context.WithValue(ctx, afterHookKey, hook)
}

// IsDoNothingHook checks if we're using a do nothing hook.
func IsDoNothingHook(hook Hook) bool {
	_, ok := hook.(doNothing)
	return ok
}
