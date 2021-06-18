// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"log"
	"time"

	"go.chromium.org/luci/common/errors"
)

// NOTE: That is just fake execs for local testing during developing phase. The correct/final execs will be introduced later.

func servodEchoActionExec(ctx context.Context, args *RunArgs) error {
	res, err := ServodGet(ctx, args, "serialname")
	if err != nil {
		return errors.Annotate(err, "servod echo exec").Err()
	} else if res.Value.GetString_() == "" {
		return errors.Reason("servod echo exec: received empty result").Err()
	}
	return nil
}

func servodLidopenActionExec(ctx context.Context, args *RunArgs) error {
	res, err := ServodGet(ctx, args, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open").Err()
	} else if res.Value.GetString_() != "yes" {
		return errors.Reason("servod lid_open: expected to received 'yes'").Err()
	}
	return nil
}

func servodLidopenRecoveryActionExec(ctx context.Context, args *RunArgs) error {
	res, err := ServodGet(ctx, args, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open recovery").Err()
	} else if res.Value.GetString_() == "yes" {
		log.Printf("Servod lid_open recovery: is not broken")
		return nil
	}
	// Fix is to first try to set `no` then 'yes'. Then verify.
	// TODO(otabek@): Remove when add right execs
	res, err = ServodSet(ctx, args, "lid_open", "no")
	if err != nil {
		return errors.Annotate(err, "servod lid_open recovery").Err()
	}
	res, err = ServodSet(ctx, args, "lid_open", "yes")
	if err != nil {
		return errors.Annotate(err, "servod lid_open recovery").Err()
	}
	// Wait 5 seconds to apply effect.
	time.Sleep(5 * time.Second)
	res, err = ServodGet(ctx, args, "lid_open")
	if err != nil {
		return errors.Annotate(err, "servod lid_open").Err()
	} else if res.Value.GetString_() == "yes" {
		log.Printf("Servod lid_open recovery: fixed")
		return nil
	}
	return errors.Reason("servod lid_open recovery: expected to received 'yes'").Err()
}

func init() {
	execMap["servod_echo"] = servodEchoActionExec
	execMap["servod_lidopen"] = servodLidopenActionExec
	execMap["servod_lidopen_recover"] = servodLidopenRecoveryActionExec
}
