// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// A DebugHook is intended to be called inside Run commands in the recovery engine.
// Its primary use case is mallet, a developer tool. This command lets mallet define
// a few methods in an object instantiating the DebugHook interface and interactively
// control the execution of a recoverylib task and artificially inject success or failure.

package debughook

import "context"

// SafeBefore safely calls the Before method of a debug hook that might be nil
// in an object that also might be nil.
func SafeBefore(ctx context.Context, db DebugHook) (string, error) {
	if db == nil {
		return "", nil
	}
	if !db.HasBefore() {
		return "", nil
	}
	return db.Before(ctx)
}

// SafeAfter safely calls the After method of a debug hook that might be nil
// in an object that also might be nil.
func SafeAfter(ctx context.Context, db DebugHook) (string, error) {
	if db == nil {
		return "", nil
	}
	if !db.HasAfter() {
		return "", nil
	}
	return db.After(ctx)
}

// DebugHook is a user-specified debug action that determines what the recovery engine will do when it is invoked.
type DebugHook interface {
	HasBefore() bool
	Before(ctx context.Context) (string, error)
	HasAfter() bool
	After(ctx context.Context) (string, error)
}

// RawDebugHook is a simple debug hook that just contains callbacks.
type RawDebugHook struct {
	BeforeHook func(ctx context.Context) (string, error)
	AfterHook  func(ctx context.Context) (string, error)
}

// HasBefore returns true if and only if we have a non-nil Before method.
func (r *RawDebugHook) HasBefore() bool {
	return r != nil && r.BeforeHook != nil
}

// HasAfter returns true if and only if we have a non-nil After method.
func (r *RawDebugHook) HasAfter() bool {
	return r != nil && r.AfterHook != nil
}

// Before invokes the Before hook.
func (r *RawDebugHook) Before(ctx context.Context) (string, error) {
	return r.BeforeHook(ctx)
}

// After invokes the After hook.
func (r *RawDebugHook) After(ctx context.Context) (string, error) {
	return r.AfterHook(ctx)
}

var _ DebugHook = &RawDebugHook{}
