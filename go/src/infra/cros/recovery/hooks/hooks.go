// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hooks

import "context"

// HookGroup is a user-specified debug action that determines what the recovery engine will do when it is invoked.
type HookGroup interface {
	BeforeAction(ctx context.Context, actionName string) (string, error)
	AfterAction(ctx context.Context, actionName string) (string, error)
}

// RawHookGroup is a simple hook that just contains callbacks.
type RawHookGroup struct {
	BeforeHook func(ctx context.Context, actionName string) (string, error)
	AfterHook  func(ctx context.Context, actionName string) (string, error)
}

// Before invokes the Before hook.
func (r *RawHookGroup) BeforeAction(ctx context.Context, actionName string) (string, error) {
	return r.BeforeHook(ctx, actionName)
}

// After invokes the After hook.
func (r *RawHookGroup) AfterAction(ctx context.Context, actionName string) (string, error) {
	return r.AfterHook(ctx, actionName)
}

var _ HookGroup = &RawHookGroup{}
