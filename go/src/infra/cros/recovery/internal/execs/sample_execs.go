// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/logger"
)

// samplePassActionExec provides example to run action which always pass.
func samplePassActionExec(ctx context.Context, args *RunArgs, actionArgs []string) error {
	return nil
}

// sampleFailActionExec provides example to run action which always fail.
func sampleFailActionExec(ctx context.Context, args *RunArgs, actionArgs []string) error {
	return errors.Reason("failed").Err()
}

// sampleSleepOneNanosecondExec sleeps for one nanosecond and records it to the metrics handler.
func sampleSleepOneNanosecondExec(ctx context.Context, args *RunArgs, actionArgs []string) error {
	action := &logger.Action{}
	if args.Metrics != nil {
		action.StartTime = time.Now()
		action, _ = args.Metrics.Create(ctx, action)
		// TODO(gregorynisbet): Uncomment when update lands.
		// defer args.Metrics.Update(ctx, action)
	}
	time.Sleep(time.Nanosecond)
	action.StopTime = time.Now()
	return nil
}

func init() {
	Register("sample_pass", samplePassActionExec)
	Register("sample_fail", sampleFailActionExec)
	Register("sample_sleep_one_nanosecond", sampleSleepOneNanosecondExec)
}
