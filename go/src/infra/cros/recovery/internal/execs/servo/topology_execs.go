// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of
// this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	// Prefix of the command to obtain usb-path to servo device
	servodToolCommand = "servodtool device -s %s usb-path"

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

// Verify that the root servo is enumerated/present on the host.
func isRootServoPresentExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	var servoPath, servoSerial, servoType, servoHub string
	var err error
	if servoPath, err = getServoPath(ctx, args); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if servoSerial, err = getServoSerial(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if servoType, err = getServoType(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if servoHub, err = getServoHub(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	log.Info(ctx, "is servo root present: success: servoSerial %q, servoType %q, servoHub %q", servoSerial, servoType, servoHub)
	return nil
}

// Execute the command on servo host and return the results as a single line.
func readLine(ctx context.Context, args *execs.RunArgs, cmd string) (string, error) {
	r := args.Access.Run(ctx, args.DUT.ServoHost.Name, cmd)
	if r.ExitCode != 0 {
		return "", errors.Reason("read line: command %q completed with exit code %q", cmd, r.ExitCode).Err()
	}
	return strings.TrimSpace(r.Stdout), nil
}

// Get the path of servo on servo host.
func getServoPath(ctx context.Context, args *execs.RunArgs) (string, error) {
	var servoPath string
	var err error
	if servoPath, err = readLine(ctx, args, fmt.Sprintf(servodToolCommand, args.DUT.ServoHost.Servo.SerialNumber)); err != nil {
		return "", errors.Annotate(err, "get servo path: servo not detected").Err()
	}
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get servo path: servo not detected, servo path is empty").Err()
	}
	return servoPath, nil
}

// Get the path of servo hub
func getServoHub(ctx context.Context, args *execs.RunArgs, servoPath string) (string, error) {
	var servoHub string
	var err error
	servoHubPath := filepath.Join(servoPath, servoHubFileName)
	if servoHub, err = readLine(ctx, args, fmt.Sprintf(fileReadCmd, servoHubPath)); err != nil {
		return "", errors.Annotate(err, "get servo hub: could not read path %q", servoHubPath).Err()
	}
	if len(servoHub) == int(0) {
		return "", errors.Reason("get servo hub: servo hub is empty").Err()
	}
	return servoHub, nil
}

// Get the value of servo serial number stored on the file system
// within servo path.
func getServoSerial(ctx context.Context, args *execs.RunArgs, servoPath string) (string, error) {
	var servoSerial string
	var err error
	serialPath := filepath.Join(servoPath, serialNumberFileName)
	if servoSerial, err = readLine(ctx, args, fmt.Sprintf(fileReadCmd, serialPath)); err != nil {
		return "", errors.Annotate(err, "get servo serial: could not read path %q", serialPath).Err()
	}
	if len(servoSerial) == int(0) {
		return "", errors.Reason("get servo serial: servo serial is empty").Err()
	}
	return servoSerial, nil
}

// Get the value of servo vid and pid stored on the file system
// withing servo path as a single string.
func getVidPid(ctx context.Context, args *execs.RunArgs, servoPath string) (string, error) {
	var vid, pid string
	var err error
	vidPath := filepath.Join(servoPath, vendorIdFileName)
	if vid, err = readLine(ctx, args, fmt.Sprintf(fileReadCmd, vidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read vendor ID file %q", vidPath).Err()
	}
	if len(vid) == int(0) {
		return "", errors.Reason("get vid pid: vendor ID is empty").Err()
	}
	pidPath := filepath.Join(servoPath, productIdFileName)
	if pid, err = readLine(ctx, args, fmt.Sprintf(fileReadCmd, pidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read product ID file %q", pidPath).Err()
	}
	if len(pid) == int(0) {
		return "", errors.Reason("get vid pid: product ID is empty").Err()
	}
	vidPid := fmt.Sprintf("%s:%s", vid, pid)
	log.Info(ctx, "Get Vid Pid: vidPid is %q", vidPid)
	return vidPid, nil
}

// Get the value of servo type based on the a fixed map of vid-pid to
// serial type string.
func getServoType(ctx context.Context, args *execs.RunArgs, servoPath string) (string, error) {
	var vidPid, servoType string
	var err error
	var ok bool
	if vidPid, err = getVidPid(ctx, args, servoPath); err != nil {
		return "", errors.Annotate(err, "get servo type").Err()
	}
	// if vidPid can be obtained without any error, it will never be
	// an empty string. So we don't need to handle the case of empty
	// vidPid.
	if servoType, ok = vidPidServoTypes[vidPid]; ok == false {
		return "", errors.Reason("get servo type: servo type for vidPid %q does not exist", vidPid).Err()
	}
	return servoType, nil
}

func init() {
	execs.Register("servo_verify_root_present", isRootServoPresentExec)
}
