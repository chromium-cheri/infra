// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
	"log"
)

func servodEchoActionExec(ctx context.Context, in *Input) *Result {
	res := in.TlwAccess.CallServod(ctx, in.Dut.Name, "serialname")
	log.Printf("Servod call: %#v", res)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: "Failed",
		}
	}
	return &Result{
		Status: StatusPass,
	}
}

func init() {
	execMap["servod_echo"] = servodEchoActionExec
}
