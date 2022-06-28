// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package debughook

import "context"

// DebugHook is a user-specified debug action that determines what the recovery engine will do when it is invoked.
type DebugHook interface {
	Before(ctx context.Context) (string, error)
	After(ctx context.Context) (string, error)
}
