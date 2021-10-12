// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of
// this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package topology

import (
	"context"
	"fmt"
	"path/filepath"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	// Prefix of the command to obtain usb-path to servo device
	servodtoolDeviceUSBPathCMD = "servodtool device -s %s usb-path"

	servoBasePath = "/sys/bus/usb/devices"

	minServoPathLength = len(servoBasePath + "/X")

	// Name of the file within servo-path that holds the serial number of servo
	serialNumberFileName = "serial"

	// Command to read the contents of a file on the file system.
	fileReadCmd = "cat %s"

	// Name of the file within servo-path that holds the servo hub info
	servoHubFileName = "devpath"

	// File containing Vendor ID
	vendorIdFileName = "idVendor"

	// File containing Product ID
	productIdFileName = "idProduct"

	// File containing Product
	productFileName = "product"

	// File containing Configuration
	configurationFileName = "configuration"

	// Various servo-types
	SERVO_V4_TYPE          = "servo_v4"
	SERVO_V4P1_TYPE        = "servo_v4p1"
	SERVO_CR50_TYPE        = "ccd_cr50"
	SERVO_C2D2_TYPE        = "c2d2"
	SERVO_SERVO_MICRO_TYPE = "servo_micro"
	SERVO_SWEETBERRY_TYPE  = "sweetberry"
)

// Mapping of various vid-pid values to servo types.
var vidPidServoTypes = map[string]string{
	"18d1:501b": SERVO_V4_TYPE,
	"18d1:520d": SERVO_V4P1_TYPE,
	"18d1:5014": SERVO_CR50_TYPE,
	"18d1:501a": SERVO_SERVO_MICRO_TYPE,
	"18d1:5041": SERVO_C2D2_TYPE,
	"18d1:5020": SERVO_SWEETBERRY_TYPE,
}

// ServoTopology represents details about the servo topology
type ServoTopology struct {
}

// ConnectedServo represents a servo device that is connected to a
// servo-host.
type ConnectedServo struct {
	// filesystem path for the servo device
	path string
	// product-type for the servo device
	product string
	// serial number for the servo device
	serial string
	// servo device based on the value of vid and pid.
	deviceType string
	// concatenatetd vendor-ID and product-ID values for the servo
	// device
	vidPid string
	// complete hub path for a servo device
	hubPath string
	// version of servo device
	version string
}

// String representation of ConnectedServo instance.
func (c *ConnectedServo) String() string {
	return fmt.Sprintf("path %q, product %q, serial %q, deviceType %q, vidPid %q, hubPath %q, version %q", c.path, c.product, c.serial, c.deviceType, c.vidPid, c.hubPath, c.version)
}

// IsGood checks whether a ConnectedServo is in good working
// condition.
func (c *ConnectedServo) IsGood(ctx context.Context) bool {
	return c.serial != "" && c.deviceType != "" && c.hubPath != ""
}

// GetRootServo fetches the root-servo for a given servo serial
// number.
func (st *ServoTopology) GetRootServo(ctx context.Context, runner execs.Runner, servoSerial string) (*ConnectedServo, error) {
	var err error
	var servo *ConnectedServo
	var devicePath string
	if devicePath, err = getRootServoPath(ctx, runner, servoSerial); err != nil {
		return nil, errors.Annotate(err, "get root servo").Err()
	}
	if servo, err = readDeviceInfo(ctx, runner, devicePath); err != nil {
		return nil, errors.Annotate(err, "get root servo").Err()
	}
	return servo, nil
}

// readDeviceInfo retrieves the ConnectedServo structure representing the
// servo for the passed devicePath
func readDeviceInfo(ctx context.Context, runner execs.Runner, devicePath string) (*ConnectedServo, error) {
	var err error
	var servo ConnectedServo
	servo.path = devicePath
	if servo.serial, err = fsReadServoSerial(ctx, runner, servo.path); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.vidPid, err = fsReadVidPid(ctx, runner, servo.path); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceType, err = servo.convertVidPidToServoType(); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.hubPath, err = extractServoHubPathFromDevicePath(ctx, runner, servo.path); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.version, err = fsReadServoFwVersion(ctx, runner, servo.path); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.product, err = fsReadServoProduct(ctx, runner, servo.path); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	log.Debug(ctx, "Read Device Info: servoPath %q, servoSerial %q, servoVidPid %q, servoType %q, servoHub %q, servoVersion %q, servoProduct %q", servo.path, servo.serial, servo.vidPid, servo.deviceType, servo.hubPath, servo.version, servo.product)
	return &servo, nil
}

// Get the path of root servo on servo host.
func getRootServoPath(ctx context.Context, runner execs.Runner, servoSerial string) (string, error) {
	var servoPath string
	var err error
	servoPath, err = runner(ctx, fmt.Sprintf(servodtoolDeviceUSBPathCMD, servoSerial))
	if err != nil {
		return "", errors.Annotate(err, "get root servo path: servo not detected").Err()
	}
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get root servo path: servo not detected, servo path is empty").Err()
	}
	return servoPath, nil
}

// Get the path of servo hub
func extractServoHubPathFromDevicePath(ctx context.Context, runner execs.Runner, devicePath string) (string, error) {
	var servoHub string
	var err error
	servoHubPath := filepath.Join(devicePath, servoHubFileName)
	if servoHub, err = runner(ctx, fmt.Sprintf(fileReadCmd, servoHubPath)); err != nil {
		return "", errors.Annotate(err, "extract servo hub path from device path: could not read path %q", servoHubPath).Err()
	}
	if len(servoHub) == int(0) {
		return "", errors.Reason("extract servo hub path from device path: servo hub is empty").Err()
	}
	return servoHub, nil
}

// Get the value of servo serial number stored on the file system
// within servo path.
func fsReadServoSerial(ctx context.Context, runner execs.Runner, servoPath string) (string, error) {
	var servoSerial string
	var err error
	serialPath := filepath.Join(servoPath, serialNumberFileName)
	if servoSerial, err = runner(ctx, fmt.Sprintf(fileReadCmd, serialPath)); err != nil {
		return "", errors.Annotate(err, "fs read servo serial: could not read path %q", serialPath).Err()
	}
	if len(servoSerial) == int(0) {
		return "", errors.Reason("fs read servo serial: servo serial is empty").Err()
	}
	return servoSerial, nil
}

// Get the value of servo vid and pid stored on the file system
// withing servo path as a single string.
func fsReadVidPid(ctx context.Context, runner execs.Runner, servoPath string) (string, error) {
	var vid, pid string
	var err error
	vidPath := filepath.Join(servoPath, vendorIdFileName)
	if vid, err = runner(ctx, fmt.Sprintf(fileReadCmd, vidPath)); err != nil {
		return "", errors.Annotate(err, "fs read vid pid: count not read vendor ID file %q", vidPath).Err()
	}
	if len(vid) == int(0) {
		return "", errors.Reason("fs read vid pid: vendor ID is empty").Err()
	}
	pidPath := filepath.Join(servoPath, productIdFileName)
	if pid, err = runner(ctx, fmt.Sprintf(fileReadCmd, pidPath)); err != nil {
		return "", errors.Annotate(err, "fs read vid pid: count not read product ID file %q", pidPath).Err()
	}
	if len(pid) == int(0) {
		return "", errors.Reason("fs read vid pid: product ID is empty").Err()
	}
	vidPid := fmt.Sprintf("%s:%s", vid, pid)
	return vidPid, nil
}

// Get the value of servo type based on the a fixed map of vid-pid to
// serial type string.
func (c *ConnectedServo) convertVidPidToServoType() (string, error) {
	var servoType string
	var ok bool
	// if vidPid has been obtained without any error, it will never be
	// an empty string. So we don't need to handle the case of empty
	// vidPid here.
	if servoType, ok = vidPidServoTypes[c.vidPid]; ok == false {
		return "", errors.Reason("convert vid pid to servo type: servo type for vidPid %q does not exist", c.vidPid).Err()
	}
	return servoType, nil
}

// Get the value of servo version
func fsReadServoFwVersion(ctx context.Context, runner execs.Runner, servoPath string) (string, error) {
	var servoConfig string
	var err error
	servoConfigPath := filepath.Join(servoPath, configurationFileName)
	if servoConfig, err = runner(ctx, fmt.Sprintf(fileReadCmd, servoConfigPath)); err != nil {
		return "", errors.Annotate(err, "fs read servo fw version: could not read path %q", servoConfigPath).Err()
	}
	if len(servoConfig) == int(0) {
		return "", errors.Reason("fs read servo fw version: servo version is empty").Err()
	}
	return servoConfig, nil
}

// Get the value of servo product
func fsReadServoProduct(ctx context.Context, runner execs.Runner, servoPath string) (string, error) {
	var servoProduct string
	var err error
	servoProductPath := filepath.Join(servoPath, productFileName)
	if servoProduct, err = runner(ctx, fmt.Sprintf(fileReadCmd, servoProductPath)); err != nil {
		return "", errors.Annotate(err, "fs read servo product: could not read path %q", servoProductPath).Err()
	}
	if len(servoProduct) == int(0) {
		return "", errors.Reason("fs read servo product: servo version is empty").Err()
	}
	return servoProduct, nil
}
