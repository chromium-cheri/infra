// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dolos

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	dolosSubCmdUpdateFirmware     = "update-firmware"
	dolosSubCmdUpdateFirmwareGlob = dolosSubCmdUpdateFirmware + " --firmware_version %s "
)

func DolosUpdateFirmware(ctx context.Context, info *execs.ExecInfo) error {
	dolosInfoFirmwareVersion := info.GetChromeos().GetDolos().FwVersion
	log.Infof(ctx, "Update dolos firmware from to %s", dolosInfoFirmwareVersion)
	_, err := RunDolosCommand(ctx, info, fmt.Sprintf(dolosSubCmdUpdateFirmwareGlob, dolosInfoFirmwareVersion))
	if err != nil {
		return errors.Annotate(err, "unable to update dolos version").Err()
	}
	return nil
}
