// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package action provides an abstract representation of the TLW API which is used by recovery
package action

import (
	"context"
)

func init() {
	execMap["dut_ping"] = func(ctx context.Context, a *Input) *Result {
		return goodResult()
	}

	execMap["dut_ssh"] = func(ctx context.Context, a *Input) *Result {
		return goodResult()
	}

	execMap["dut_os_version"] = func(ctx context.Context, a *Input) *Result {
		return goodResult()
	}
}
