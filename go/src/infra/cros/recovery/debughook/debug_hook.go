// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package debughook

import "context"

func SafeBefore(ctx context.Context, db DebugHook) (string, error) {
	if db == nil {
		return "", nil
	}
	if !db.HasBefore() {
		return "", nil
	}
	return db.Before(ctx)
}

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

type RawDebugHook struct {
	BeforeHook func (ctx context.Context) (string, error)
	AfterHook func (ctx context.Context) (string, error)
}

func (r *RawDebugHook) HasBefore() bool {
	return r != nil && r.BeforeHook != nil
}

func (r *RawDebugHook) HasAfter() bool {
	return r != nil && r.AfterHook != nil
}

func (r *RawDebugHook) Before(ctx context.Context) (string, error) {
	return r.BeforeHook(ctx)
}

func (r *RawDebugHook) After(ctx context.Context) (string, error) {
	return r.AfterHook(ctx)
}

var _ DebugHook = &RawDebugHook{}
