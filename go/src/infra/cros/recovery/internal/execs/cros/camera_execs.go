// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/cros/camera"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// auditCameraExec audit the camera of DUT and updates the camera state.
// The state is based on the condition as follows:
// - if there is no camera: "not detected"
// -  if all usb camera can capture frame: "normal"
// - else set as "need replacement"
func auditCameraExec(ctx context.Context, info *execs.ExecInfo) error {
	cameraInfo := info.GetChromeos().GetCamera()

	cameraCount, err := camera.CameraGetCount(ctx, info)
	if err != nil {
		return err
	}
	if cameraCount == 0 {
		cameraInfo.State = tlw.HardwareState_HARDWARE_NOT_DETECTED
		return nil
	}

	var errs []error
	for cameraIndex := 0; cameraIndex < cameraCount; cameraIndex++ {
		interfaceType, err := camera.CameraGetInterfaceType(ctx, info, cameraIndex)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		switch interfaceType {
		case "usb":
			if err := camera.CameraCanCaptureFrame(ctx, info, cameraIndex); err != nil {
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
