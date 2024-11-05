// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"

	"go.chromium.org/luci/common/errors"
)

const (
	cameraCountCmd         = "cros_config /camera count"
	cameraInterfaceTypeCmd = "cros_config /camera/devices/%d interface"
	cameraCaptureFrameCmd  = "yavta -c5 /dev/video%d"
)

// cameraRunCmd runs command and put output on logs.
func cameraRunCmd(ctx context.Context, info *execs.ExecInfo, cmd string) (string, error) {
	res, err := info.DefaultRunner()(ctx, info.GetExecTimeout(), cmd)
	log.Debugf(ctx, "camera command \"%s\" shows: %s", cmd, res)
	if err != nil {
		log.Errorf(ctx, "camera command \"%s\" errored: %s", cmd, err.Error())
	}
	return res, err
}

// cameraGetCount get the number of camera on DUT.
func cameraGetCount(ctx context.Context, info *execs.ExecInfo) (int, error) {
	res, err := cameraRunCmd(ctx, info, cameraCountCmd)
	if err != nil {
		return 0, errors.Annotate(err, "audit camera: unable to convert camera count.").Err()
	}
	cameraCount, err := strconv.Atoi(strings.TrimSpace(res))
	if err != nil {
		return 0, errors.Annotate(err, "audit camera: unable to convert camera count.").Err()
	}
	return cameraCount, nil
}

// cameraGetInterfaceType tries to capture a frame.
func cameraGetInterfaceType(ctx context.Context, info *execs.ExecInfo, cameraIndex int) (string, error) {
	res, err := cameraRunCmd(ctx, info, fmt.Sprintf(cameraInterfaceTypeCmd, cameraIndex))
	if err != nil {
		return "", errors.Annotate(err, "audit camera: unable to get camera interface type for camera index: %d.", cameraIndex).Err()
	}
	return res, nil
}

// cameraCanCaptureFrame tries to capture a frame.
// The capture takes maximum 10 second time and returns error if failed
func cameraCanCaptureFrame(ctx context.Context, info *execs.ExecInfo, cameraIndex int) error {
	_, err := cameraRunCmd(ctx, info, fmt.Sprintf(cameraCaptureFrameCmd, cameraIndex))
	if err != nil {
		return errors.Annotate(err, "audit camera: unable to capture frame for camera index: %d.", cameraIndex).Err()
	}
	return nil
}

// auditCameraExec audit the camera of DUT and updates the camera state.
// The state is based on the condition as follows:
// - if there is no camera: "not detected"
// -  if all usb camera can capture frame: "normal"
// - else set as "need replacement"
func auditCameraExec(ctx context.Context, info *execs.ExecInfo) error {
	cameraInfo := info.GetChromeos().GetCamera()

	cameraCount, err := cameraGetCount(ctx, info)
	if err != nil {
		return err
	}
	if cameraCount == 0 {
		cameraInfo.State = tlw.HardwareState_HARDWARE_NOT_DETECTED
		return nil
	}

	var errs []error
	for cameraIndex := 0; cameraIndex < cameraCount; cameraIndex++ {
		interfaceType, err := cameraGetInterfaceType(ctx, info, cameraIndex)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		switch interfaceType {
		case "usb":
			if err := cameraCanCaptureFrame(ctx, info, cameraIndex); err != nil {
				errs = append(errs, err)
				continue
			}
		default:
			log.Errorf(ctx, "audit camera: ignoring interface type %s for camera index: %d", interfaceType, cameraIndex)
		}
	}

	err = errors.Join(errs...)
	if err != nil {
		cameraInfo.State = tlw.HardwareState_HARDWARE_NEED_REPLACEMENT
		return err
	}

	cameraInfo.State = tlw.HardwareState_HARDWARE_NORMAL
	return nil
}

func init() {
	execs.Register("cros_audit_camera", auditCameraExec)
}
