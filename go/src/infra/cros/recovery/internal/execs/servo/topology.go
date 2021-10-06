// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of
// this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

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

type ServoPath string
type ServoSerial string
type ServoType string
type ServoHub string

// ServoTopology represents details about the servo topology
type ServoTopology struct {
	servoPath   ServoPath
	servoSerial ServoSerial
	servoType   ServoType
	servoHub    ServoHub
	initialized bool
}

func (st *ServoTopology) initialize(ctx context.Context, readLine execs.ReadLine, args *execs.RunArgs) error {
	var err error
	st.initialized = true
	if st.servoPath, err = getServoPath(readLine, args); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if st.servoSerial, err = getServoSerial(readLine, st.servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if st.servoType, err = getServoType(readLine, st.servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	if st.servoHub, err = getServoHub(readLine, st.servoPath); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	log.Info(ctx, "Servo Topology Initialize: servoPath %q, servoSerial %q, servoType %q, servoHub %q", st.servoPath, st.servoSerial, st.servoType, st.servoHub)
	return nil
}

func (st *ServoTopology) isGood(ctx context.Context, readLine execs.ReadLine, args *execs.RunArgs) error {
	if !st.initialized {
		if err := st.initialize(ctx, readLine, args); err != nil {
			return errors.Annotate(err, "is good").Err()
		}
	}
	if st.servoPath == "" {
		return errors.Reason("is good: servo path is not initialized").Err()
	}
	if st.servoSerial == "" {
		return errors.Reason("is good: servo serial is not initialized").Err()
	}
	if st.servoType == "" {
		return errors.Reason("is good: servo type is not initialized").Err()
	}
	if st.servoHub == "" {
		return errors.Reason("is good: servo hub is not initialized").Err()
	}
	return nil
}

// Get the path of servo on servo host.
func getServoPath(readLine execs.ReadLine, args *execs.RunArgs) (ServoPath, error) {
	var servoPath string
	var err error
	if servoPath, err = readLine(fmt.Sprintf(servodtoolDeviceUSBPathCMD, args.DUT.ServoHost.Servo.SerialNumber)); err != nil {
		return "", errors.Annotate(err, "get servo path: servo not detected").Err()
	}
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get servo path: servo not detected, servo path is empty").Err()
	}
	return ServoPath(servoPath), nil
}

// Get the path of servo hub
func getServoHub(readLine execs.ReadLine, servoPath ServoPath) (ServoHub, error) {
	var servoHub string
	var err error
	servoHubPath := filepath.Join(string(servoPath), servoHubFileName)
	if servoHub, err = readLine(fmt.Sprintf(fileReadCmd, servoHubPath)); err != nil {
		return "", errors.Annotate(err, "get servo hub: could not read path %q", servoHubPath).Err()
	}
	if len(servoHub) == int(0) {
		return "", errors.Reason("get servo hub: servo hub is empty").Err()
	}
	return ServoHub(servoHub), nil
}

// Get the value of servo serial number stored on the file system
// within servo path.
func getServoSerial(readLine execs.ReadLine, servoPath ServoPath) (ServoSerial, error) {
	var servoSerial string
	var err error
	serialPath := filepath.Join(string(servoPath), serialNumberFileName)
	if servoSerial, err = readLine(fmt.Sprintf(fileReadCmd, serialPath)); err != nil {
		return "", errors.Annotate(err, "get servo serial: could not read path %q", serialPath).Err()
	}
	if len(servoSerial) == int(0) {
		return "", errors.Reason("get servo serial: servo serial is empty").Err()
	}
	return ServoSerial(servoSerial), nil
}

// Get the value of servo vid and pid stored on the file system
// withing servo path as a single string.
// func getVidPid(ctx context.Context, args *execs.RunArgs, servoPath string) (string, error) {
func getVidPid(readLine execs.ReadLine, servoPath string) (string, error) {
	var vid, pid string
	var err error
	vidPath := filepath.Join(servoPath, vendorIdFileName)
	if vid, err = readLine(fmt.Sprintf(fileReadCmd, vidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read vendor ID file %q", vidPath).Err()
	}
	if len(vid) == int(0) {
		return "", errors.Reason("get vid pid: vendor ID is empty").Err()
	}
	pidPath := filepath.Join(servoPath, productIdFileName)
	if pid, err = readLine(fmt.Sprintf(fileReadCmd, pidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read product ID file %q", pidPath).Err()
	}
	if len(pid) == int(0) {
		return "", errors.Reason("get vid pid: product ID is empty").Err()
	}
	vidPid := fmt.Sprintf("%s:%s", vid, pid)
	return vidPid, nil
}

// Get the value of servo type based on the a fixed map of vid-pid to
// serial type string.
func getServoType(readLine execs.ReadLine, servoPath ServoPath) (ServoType, error) {
	var vidPid, servoType string
	var err error
	var ok bool
	if vidPid, err = getVidPid(readLine, string(servoPath)); err != nil {
		return "", errors.Annotate(err, "get servo type").Err()
	}
	// if vidPid can be obtained without any error, it will never be
	// an empty string. So we don't need to handle the case of empty
	// vidPid.
	if servoType, ok = vidPidServoTypes[vidPid]; ok == false {
		return "", errors.Reason("get servo type: servo type for vidPid %q does not exist", vidPid).Err()
	}
	return ServoType(servoType), nil
}
