// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package camera contains utilities for auditing camera on DUTs.
package camera

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	cameraCountCmd         = "cros_config /camera count"
	cameraInterfaceTypeCmd = "cros_config /camera/devices/%d interface"
	cameraCaptureFrameCmd  = "yavta -c5 /dev/video%d"
)

// CameraRunCmd runs command and put output on logs.
func CameraRunCmd(ctx context.Context, info *execs.ExecInfo, cmd string) (string, error) {
	res, err := info.DefaultRunner()(ctx, info.GetExecTimeout(), cmd)
	log.Debugf(ctx, "camera command \"%s\" shows: %s", cmd, res)
	if err != nil {
		log.Errorf(ctx, "camera command \"%s\" errored: %s", cmd, err.Error())
	}
	return res, err
}

// CameraGetCount get the number of camera on DUT.
func CameraGetCount(ctx context.Context, info *execs.ExecInfo) (int, error) {
	res, err := CameraRunCmd(ctx, info, cameraCountCmd)
	if err != nil {
		return 0, errors.Annotate(err, "audit camera: unable to convert camera count.").Err()
	}
	cameraCount, err := strconv.Atoi(strings.TrimSpace(res))
	if err != nil {
		return 0, errors.Annotate(err, "audit camera: unable to convert camera count.").Err()
	}
	return cameraCount, nil
}

// CameraGetInterfaceType tries to capture a frame.
func CameraGetInterfaceType(ctx context.Context, info *execs.ExecInfo, cameraIndex int) (string, error) {
	res, err := CameraRunCmd(ctx, info, fmt.Sprintf(cameraInterfaceTypeCmd, cameraIndex))
	if err != nil {
		return "", errors.Annotate(err, "audit camera: unable to get camera interface type for camera index: %d.", cameraIndex).Err()
	}
	return res, nil
}

// CameraCanCaptureFrame tries to capture a frame.
// The capture takes maximum 10 second time and returns error if failed
func CameraCanCaptureFrame(ctx context.Context, info *execs.ExecInfo, cameraIndex int) error {
	_, err := CameraRunCmd(ctx, info, fmt.Sprintf(cameraCaptureFrameCmd, cameraIndex))
	if err != nil {
		return errors.Annotate(err, "audit camera: unable to capture frame for camera index: %d.", cameraIndex).Err()
	}
	return nil
}
