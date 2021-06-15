// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"log"
	"time"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
)

var defaultServodOptions = &tlw.ServodOptions{RecoveryMode: true}

// TODO(otabek@): Extract all commands to contants.
// NOTE: That is just fake execs for local testing during developing phase. The correct/final execs will be introduced later.

func callServod(ctx context.Context, in *Input, method tlw.ServodMethod, command string, vals ...interface{}) (*tlw.CallServodResponse, error) {
	args := append([]interface{}{command}, vals...)
	res := in.Access.CallServod(ctx, &tlw.CallServodRequest{
		Resource: in.DUT.Name,
		Method:   method,
		Args:     xmlrpc.PackToXMLRPCValues(args...),
		Options:  defaultServodOptions,
	})
	log.Printf("call servod %q: received %s", command, res.Value.String())
	if res.Fault {
		return nil, errors.Reason("run servod %q: %s", command, res.Value.GetString_()).Err()
	}
	return res, nil
}

func servodEchoActionExec(ctx context.Context, in *Input) error {
	res, err := callServod(ctx, in, tlw.ServodMethodGet, "serialname")
	if err != nil {
		return errors.Annotate(err, "servod echo exec").Err()
	} else if res.Value.GetString_() == "" {
		return errors.Reason("servod echo exec: received empty result").Err()
	}
	return nil
}

func servodLidopenActionExec(ctx context.Context, in *Input) error {
	res, err := callServod(ctx, in, tlw.ServodMethodGet, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open exec").Err()
	} else if res.Value.GetString_() != "yes" {
		return errors.Reason("servod echo exec: expected to received 'yes'").Err()
	}
	// TODO(otabek@): Remove when add right execs
	// Set lid_open to no.
	res, err = callServod(ctx, in, tlw.ServodMethodSet, "lid_open", "no")
	if err != nil {
		return errors.Annotate(err, "servod set lid_open exec to 'no'").Err()
	}
	res, err = callServod(ctx, in, tlw.ServodMethodGet, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open exec").Err()
	} else if res.Value.GetString_() != "no" {
		return errors.Reason("servod echo exec: expected to received 'no'").Err()
	}
	// Set lid_open to yes.
	res, err = callServod(ctx, in, tlw.ServodMethodSet, "lid_open", "yes")
	if err != nil {
		return errors.Annotate(err, "servod set lid_open exec to 'yes'").Err()
	}
	res, err = callServod(ctx, in, tlw.ServodMethodGet, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open exec").Err()
	} else if res.Value.GetString_() != "yes" {
		return errors.Reason("servod echo exec: expected to received 'yes'").Err()
	}
	return nil
}

func servodEcResetActionExec(ctx context.Context, in *Input) error {
	_, err := callServod(ctx, in, tlw.ServodMethodSet, "power_state", "reset")
	if err != nil {
		return errors.Annotate(err, "servod ec reset").Err()
	}
	// Reboot takes more then 30 seconds. Wait 30 before start check.
	time.Sleep(30 * time.Second)
	return retry.LimitTime(1*time.Second, 2*time.Minute, func() error {
		err := in.Access.Ping(ctx, in.DUT.Name, 1)
		return errors.Annotate(err, "servod ec reset: dut ping").Err()
	})
}

func init() {
	execMap["servod_echo"] = servodEchoActionExec
	execMap["servod_lidopen"] = servodLidopenActionExec
	execMap["servod_ec_reset"] = servodEcResetActionExec
}
