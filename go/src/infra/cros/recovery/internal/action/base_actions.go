// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
)

// dummyPassActionExec provides example to run action which always pass.
func dummyPassActionExec(ctx context.Context, in *Input) *Result {
	return &Result{
		Status:      StatusPass,
		Explanation: "Passed",
	}
}

// dummyFailActionExec provides example to run action which always fail.
func dummyFailActionExec(ctx context.Context, in *Input) *Result {
	return &Result{
		Status:      StatusFail,
		Explanation: "Failed",
	}
}

func init() {
	execMap["dummy_pass"] = dummyPassActionExec
	execMap["dummy_fail"] = dummyFailActionExec
}
