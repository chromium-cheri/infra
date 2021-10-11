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

type DevicePath string
type DeviceProduct string
type DeviceSerial string
type DeviceType string
type DeviceVidPid string
type DeviceHubPath string
type DeviceVersion string

type ConnectedServo struct {
	devicePath    DevicePath
	deviceProduct DeviceProduct
	deviceSerial  DeviceSerial
	deviceType    DeviceType
	deviceVidPid  DeviceVidPid
	deviceHubPath DeviceHubPath
	deviceVersion DeviceVersion
}

func (c *ConnectedServo) IsGood(ctx context.Context, readLine execs.ReadLine, args *execs.RunArgs) bool {
	return c.deviceSerial != "" && c.deviceType != "" && c.deviceHubPath != ""
}

func (st *ServoTopology) GetRootServo(ctx context.Context, readLine execs.ReadLine, args *execs.RunArgs) (*ConnectedServo, error) {
	var err error
	var servo *ConnectedServo
	var devicePath DevicePath
	if devicePath, err = getRootServoPath(readLine, args); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo, err = getDevice(ctx, readLine, devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	log.Info(ctx, "Servo Topology Initialize: servoPath %q, servoSerial %q, servoType %q, servoHub %q", servo.devicePath, servo.deviceSerial, servo.deviceType, servo.deviceHubPath)
	return servo, nil
}

func getDevice(ctx context.Context, readLine execs.ReadLine, devicePath DevicePath) (*ConnectedServo, error) {
	var err error
	var servo ConnectedServo
	servo.devicePath = devicePath
	if servo.deviceSerial, err = getServoSerial(readLine, servo.devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceVidPid, err = getVidPid(readLine, servo.devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceType, err = getServoType(readLine, servo.deviceVidPid); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceHubPath, err = getServoHub(readLine, servo.devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceVersion, err = getServoVersion(readLine, servo.devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	if servo.deviceProduct, err = getServoProduct(readLine, servo.devicePath); err != nil {
		return nil, errors.Annotate(err, "is servo root present").Err()
	}
	log.Info(ctx, "Servo Topology Initialize: servoPath %q, servoSerial %q, servoVidPid %q, servoType %q, servoHub %q, servoVersion %q, servoProduct %q", servo.devicePath, servo.deviceSerial, servo.deviceVidPid, servo.deviceType, servo.deviceHubPath, servo.deviceVersion, servo.deviceProduct)
	return &servo, nil
}

// Get the path of root servo on servo host.
func getRootServoPath(readLine execs.ReadLine, args *execs.RunArgs) (DevicePath, error) {
	var servoPath string
	var err error
	if servoPath, err = readLine(fmt.Sprintf(servodtoolDeviceUSBPathCMD, args.DUT.ServoHost.Servo.SerialNumber)); err != nil {
		return "", errors.Annotate(err, "get servo path: servo not detected").Err()
	}
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get servo path: servo not detected, servo path is empty").Err()
	}
	return DevicePath(servoPath), nil
}

// Get the path of servo hub
func getServoHub(readLine execs.ReadLine, servoPath DevicePath) (DeviceHubPath, error) {
	var servoHub string
	var err error
	servoHubPath := filepath.Join(string(servoPath), servoHubFileName)
	if servoHub, err = readLine(fmt.Sprintf(fileReadCmd, servoHubPath)); err != nil {
		return "", errors.Annotate(err, "get servo hub: could not read path %q", servoHubPath).Err()
	}
	if len(servoHub) == int(0) {
		return "", errors.Reason("get servo hub: servo hub is empty").Err()
	}
	return DeviceHubPath(servoHub), nil
}

// Get the value of servo serial number stored on the file system
// within servo path.
func getServoSerial(readLine execs.ReadLine, servoPath DevicePath) (DeviceSerial, error) {
	var servoSerial string
	var err error
	serialPath := filepath.Join(string(servoPath), serialNumberFileName)
	if servoSerial, err = readLine(fmt.Sprintf(fileReadCmd, serialPath)); err != nil {
		return "", errors.Annotate(err, "get servo serial: could not read path %q", serialPath).Err()
	}
	if len(servoSerial) == int(0) {
		return "", errors.Reason("get servo serial: servo serial is empty").Err()
	}
	return DeviceSerial(servoSerial), nil
}

// Get the value of servo vid and pid stored on the file system
// withing servo path as a single string.
func getVidPid(readLine execs.ReadLine, servoPath DevicePath) (DeviceVidPid, error) {
	var vid, pid string
	var err error
	var sPath = string(servoPath)
	vidPath := filepath.Join(sPath, vendorIdFileName)
	if vid, err = readLine(fmt.Sprintf(fileReadCmd, vidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read vendor ID file %q", vidPath).Err()
	}
	if len(vid) == int(0) {
		return "", errors.Reason("get vid pid: vendor ID is empty").Err()
	}
	pidPath := filepath.Join(sPath, productIdFileName)
	if pid, err = readLine(fmt.Sprintf(fileReadCmd, pidPath)); err != nil {
		return "", errors.Annotate(err, "get vid pid: count not read product ID file %q", pidPath).Err()
	}
	if len(pid) == int(0) {
		return "", errors.Reason("get vid pid: product ID is empty").Err()
	}
	vidPid := fmt.Sprintf("%s:%s", vid, pid)
	return DeviceVidPid(vidPid), nil
}

// Get the value of servo type based on the a fixed map of vid-pid to
// serial type string.
func getServoType(readLine execs.ReadLine, servoVidPid DeviceVidPid) (DeviceType, error) {
	var vidPid, servoType string
	var ok bool
	// if vidPid has been obtained without any error, it will never be
	// an empty string. So we don't need to handle the case of empty
	// vidPid here.
	if servoType, ok = vidPidServoTypes[string(servoVidPid)]; ok == false {
		return "", errors.Reason("get servo type: servo type for vidPid %q does not exist", vidPid).Err()
	}
	return DeviceType(servoType), nil
}

// Get the value of servo version
func getServoVersion(readLine execs.ReadLine, servoPath DevicePath) (DeviceVersion, error) {
	var servoConfig string
	var err error
	servoConfigPath := filepath.Join(string(servoPath), configurationFileName)
	if servoConfig, err = readLine(fmt.Sprintf(fileReadCmd, servoConfigPath)); err != nil {
		return "", errors.Annotate(err, "get servo hub: could not read path %q", servoConfigPath).Err()
	}
	if len(servoConfig) == int(0) {
		return "", errors.Reason("get servo version: servo version is empty").Err()
	}
	return DeviceVersion(servoConfig), nil
}

// Get the value of servo product
func getServoProduct(readLine execs.ReadLine, servoPath DevicePath) (DeviceProduct, error) {
	var servoProduct string
	var err error
	servoProductPath := filepath.Join(string(servoPath), productFileName)
	if servoProduct, err = readLine(fmt.Sprintf(fileReadCmd, servoProductPath)); err != nil {
		return "", errors.Annotate(err, "get servo hub: could not read path %q", servoProductPath).Err()
	}
	if len(servoProduct) == int(0) {
		return "", errors.Reason("get servo version: servo version is empty").Err()
	}
	return DeviceProduct(servoProduct), nil
}
