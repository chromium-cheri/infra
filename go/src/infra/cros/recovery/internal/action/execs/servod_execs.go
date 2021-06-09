// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
)

var defaultServoOptions = &tlw.ServodOptions{RecoveryMode: true}

// NOTE: That is just fake execs for local testing during developing phase. The correct/final execs will be introduced later.

func getServoRequest(in *Input, command string) (*tlw.CallServoRequest, error) {
	args, err := xmlrpc.PackToXMLRPCValues(command)
	if err != nil {
		return nil, errors.Annotate(err, "create request").Err()
	}
	return &tlw.CallServoRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodGet,
		Args:     args,
		Options:  defaultServoOptions,
	}, nil
}

func setServoRequest(in *Input, command string, value interface{}) (*tlw.CallServoRequest, error) {
	args, err := xmlrpc.PackToXMLRPCValues(command, value)
	if err != nil {
		return nil, errors.Annotate(err, "create request").Err()
	}
	return &tlw.CallServoRequest{
		Resource: in.DUT.Name,
		Method:   tlw.ServodMethodSet,
		Args:     args,
		Options:  defaultServoOptions,
	}, nil
}

func servodEchoActionExec(ctx context.Context, in *Input) *Result {
	req, err := getServoRequest(in, "serialname")
	if err != nil {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", err),
		}
	}
	res := in.Access.CallServod(ctx, req)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", res.Value.GetString_()),
		}
	}
	if res.Value.GetString_() == "" {
		return &Result{
			Status:      StatusFail,
			Explanation: "Received empty serial",
		}
	}
	return &Result{
		Status:      StatusPass,
		Explanation: fmt.Sprintf("Received serial: %s", res.Value.GetString_()),
	}
}
func servodLidopenActionExec(ctx context.Context, in *Input) *Result {
	gr, err := getServoRequest(in, "lid_open")
	if err != nil {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", err),
		}
	}
	res := in.Access.CallServod(ctx, gr)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", res.Value.GetString_()),
		}
	}
	if res.Value.GetString_() != "yes" {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Received unexpected value: %s", res.Value.GetString_()),
		}
	}
	// Set lid_open:yes
	srNo, err := setServoRequest(in, "lid_open", "no")
	if err != nil {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", err),
		}
	}
	res = in.Access.CallServod(ctx, srNo)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed to set lid_open:no"),
		}
	}
	res = in.Access.CallServod(ctx, gr)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", res.Value.GetString_()),
		}
	}
	if res.Value.GetString_() != "no" {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Received unexpected value: %s", res.Value.GetString_()),
		}
	}
	// Set lid_open:yes
	srYes, err := setServoRequest(in, "lid_open", "yes")
	if err != nil {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", err),
		}
	}
	res = in.Access.CallServod(ctx, srYes)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed to set lid_open:yes"),
		}
	}
	// Verify new state
	res = in.Access.CallServod(ctx, gr)
	if res.Fault {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Failed: %s", res.Value.GetString_()),
		}
	}
	if res.Value.GetString_() != "yes" {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Received unexpected value: %s", res.Value.GetString_()),
		}
	}
	return &Result{
		Status: StatusPass,
	}
}

func init() {
	execMap["servod_echo"] = servodEchoActionExec
	execMap["servod_lidopen"] = servodLidopenActionExec
}
