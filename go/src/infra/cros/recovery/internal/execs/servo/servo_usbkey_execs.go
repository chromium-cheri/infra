// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/servo"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/servo/topology"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/logger/metrics"

	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

func servoUSBHasCROSStableImageExec(ctx context.Context, info *execs.ExecInfo) error {
	sv, err := info.Versioner().Cros(ctx, info.RunArgs.DUT.Name)
	if err != nil {
		return errors.Annotate(err, "servo usb-key has cros stable image").Err()
	}
	expectedImage := sv.OSImage
	if expectedImage == "" {
		return errors.Reason("servo usb-key has cros stable image: stable image is not specified").Err()
	}
	run := info.NewRunner(info.RunArgs.DUT.ServoHost.Name)
	servod := info.NewServod()
	logger := info.NewLogger()
	usbPath, err := servo.USBDrivePath(ctx, false, run, servod, logger)
	if err != nil {
		return errors.Annotate(err, "servo usb-key has cros stable image").Err()
	}
	imageName, err := servo.ChromeOSImageNameFromUSBDrive(ctx, usbPath, run, servod, logger)
	if err != nil {
		return errors.Annotate(err, "servo usb-key has cros stable image").Err()
	}
	if strings.Contains(expectedImage, imageName) {
		log.Infof(ctx, "The image %q found on USB-key and match to stable version", imageName)
		return nil
	}
	return errors.Reason("servo usb-key has cros stable image: expected %q but found %q", expectedImage, imageName).Err()
}

// servoUpdateUSBKeyHistoryExec will update the inventory record for the servo's usbkey stick with the latest information.
func servoUpdateUSBKeyHistoryExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.RunArgs.DUT.ServoHost == nil || info.RunArgs.DUT.ServoHost.Servo == nil || info.RunArgs.DUT.ServoHost.Servo.USBDevice == nil {
		return errors.Reason("servo update usbkey history: missing servohost/servo/usb information").Err()
	}
	usbDeviceFromInv := info.RunArgs.DUT.ServoHost.Servo.USBDevice
	servoSerial := info.RunArgs.DUT.ServoHost.Servo.SerialNumber
	usbDevice, err := topology.USBDevice(ctx, info.NewRunner(info.RunArgs.DUT.ServoHost.Name), servoSerial)
	if err != nil {
		return errors.Annotate(err, "servo update usbkey history").Err()
	}
	var needUpdateRecord bool
	// Two cases where we need to update the record for usbkey.
	//
	// 1) USB history not existed in inventory
	// 2) USB history existed inventory, but serial doesn't match with the current serial of the usbkey.
	if usbDeviceFromInv.Serial == "" || usbDeviceFromInv.Serial != usbDevice.Serial {
		needUpdateRecord = true
		usbDevice.UpdateTime = timestamppb.New(time.Now())
	}
	// Add to karte record if inventory needs to be updated.
	if needUpdateRecord {
		// Keep record of new USB-Drive being used in the setup.
		newUSBAction := &metrics.Action{
			// TODO(@gregorynisbet): When karte' Search API is capable of taking in asset tag,
			// change the query to use asset tag instead of using hostname.
			Hostname:   info.RunArgs.DUT.Name,
			ActionKind: metrics.USBkeyDetectionKind,
			StartTime:  usbDevice.UpdateTime.AsTime(),
			StopTime:   usbDevice.UpdateTime.AsTime(),
			Status:     metrics.ActionStatusSuccess,
			Observations: []*metrics.Observation{
				metrics.NewStringObservation("serial", usbDevice.Serial),
				metrics.NewStringObservation("manufacturer", usbDevice.Manufacturer),
			},
		}
		if mErr := info.RunArgs.Metrics.Create(ctx, newUSBAction); mErr != nil {
			log.Debugf(ctx, "Update USB-key history: cannot create karte metrics: %s", mErr)
		}
		// Keep record of the old/replaced USB-Drive being used in the setup.
		if usbDeviceFromInv.Serial != usbDevice.Serial {
			var timeElapsedSinceLastUSB time.Duration
			if usbDeviceFromInv.UpdateTime == nil {
				log.Debugf(ctx, "Update USB-key history: missing inventory's USB update time")
			} else {
				timeElapsedSinceLastUSB = usbDevice.UpdateTime.AsTime().Sub(usbDeviceFromInv.UpdateTime.AsTime())
			}
			replacedUSBAction := &metrics.Action{
				Hostname:   info.RunArgs.DUT.Name,
				ActionKind: metrics.USBKeyReplacedKind,
				StartTime:  usbDevice.UpdateTime.AsTime(),
				StopTime:   usbDevice.UpdateTime.AsTime(),
				Status:     metrics.ActionStatusSuccess,
				Observations: []*metrics.Observation{
					metrics.NewStringObservation("serial", usbDeviceFromInv.Serial),
					metrics.NewStringObservation("manufacturer", usbDeviceFromInv.Manufacturer),
					metrics.NewStringObservation("duration", timeElapsedSinceLastUSB.String()),
				},
			}
			if mErr := info.RunArgs.Metrics.Create(ctx, replacedUSBAction); mErr != nil {
				log.Debugf(ctx, "Update USB-key history: cannot create karte metrics: %s", mErr)
			}
		}
	}
	// Updating inventory record.
	usbDeviceFromInv = usbDevice
	return nil
}

func init() {
	execs.Register("servo_usbkey_has_stable_image", servoUSBHasCROSStableImageExec)
	execs.Register("servo_update_usbkey_history", servoUpdateUSBKeyHistoryExec)
}
