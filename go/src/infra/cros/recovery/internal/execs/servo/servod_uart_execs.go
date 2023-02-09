// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"path/filepath"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/servo"
	"infra/cros/recovery/internal/execs"
)

func startUartCapturingExec(ctx context.Context, info *execs.ExecInfo) error {
	err := servo.StartUartCapturing(ctx, info.NewServod())
	return errors.Annotate(err, "start UART captiring").Err()
}
func stoptUartCapturingExec(ctx context.Context, info *execs.ExecInfo) error {
	err := servo.StopUartCapturing(ctx, info.NewServod())
	return errors.Annotate(err, "stop UART captiring").Err()
}

func saveUartCapturingExec(ctx context.Context, info *execs.ExecInfo) error {
	dir := filepath.Join(info.GetLogRoot(), info.GetChromeos().GetServo().GetName())
	err := servo.SaveUartStreamToFiles(ctx, info.NewServod(), dir)
	return errors.Annotate(err, "save UART captiring").Err()
}

func init() {
	execs.Register("servod_start_uart_capturing", startUartCapturingExec)
	execs.Register("servod_stop_uart_capturing", stoptUartCapturingExec)
	execs.Register("servod_save_uart_capturing", saveUartCapturingExec)
}
