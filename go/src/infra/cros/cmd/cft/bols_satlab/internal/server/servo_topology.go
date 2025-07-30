// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

const (
	servoBasePath = "/sys/bus/usb/devices"

	minServoPathLength = len(servoBasePath + "/X")

	// Name of the file within servo-path that holds the serial number of servo
	serialNumberFileName = "serial"

	// This character delimits the prefix that represents base-name of
	// servo hub path. For example, given the root servo base name
	// '1-3.2.1', the prefix '1-3.2' represents the servo hub. The
	// character '.' delineates this prefix within the complete base
	// name.
	servoTailSplitter = "."

	// File containing Vendor ID
	vendorIdFileName = "idVendor"

	// File containing Product ID
	productIdFileName = "idProduct"

	// Name of the file within servo-path that holds the servo hub info
	servoHubFileName = "devpath"

	// File containing Product
	productFileName = "product"

	// File containing Configuration
	configurationFileName = "configuration"
)

// Mapping of various vid-pid values to servo types.
var vidPidServoTypes = map[string]string{
	"18d1:501b": "servo_v4",
	"18d1:520d": "servo_v4p1",
	"18d1:5014": "ccd_gsc",
	"18d1:504a": "ccd_gsc",
	"18d1:5066": "ccd_gsc",
	"18d1:501a": "servo_micro",
	"18d1:5041": "c2d2",
	"18d1:5020": "sweetberry",
}

// getRootServoPath gets the path of root servo on servo host.
func (s *service) getRootServoPath(ctx context.Context, containerName, servoSerial string) (string, error) {
	c, err := dockerClient(ctx, containerName)
	if err != nil {
		return "", errors.Annotate(err, "get root servo path").Err()
	}
	args := []string{"servodtool", "device", "-s", servoSerial, "usb-path"}
	out, _, err := containerExecCmd(ctx, c, containerName, args, time.Minute)
	if err != nil {
		return "", errors.Annotate(err, "get root servo path: servo not detected").Err()
	}
	servoPath := string(out)
	if len(servoPath) < minServoPathLength {
		return "", errors.Reason("get root servo path: servo not detected, servo path is empty").Err()
	}
	return servoPath, nil
}

// allSerialFilePaths returns all the path of the device that has the serial number.
func (s *service) allSerialFilePaths(ctx context.Context, containerName, servoSerial string) ([]string, error) {
	servoHub, err := s.findServoHub(ctx, containerName, servoSerial)
	s.logger.Println("servoHub for ", servoSerial, " ", servoHub)
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	// Find all serial files of devices under servo-hub. Each device
	// has to have a serial number.
	c, err := dockerClient(ctx, containerName)
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	args := []string{"find", servoHub + "/", "-name", "serial"}
	v, _, err := containerExecCmd(ctx, c, containerName, args, time.Minute)
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	return strings.Split(string(v), "\n"), nil
}

// Find the servo hub path. This is the directory that contains
// details within subdirectries about all available servo devices.
// The root servo is connected directly to the servo-hub. To find
// other servos connected to the hub we need find the path to the
// servo-hub. The servod-tool always return direct path to the servo,
// such as:
//
//	/sys/bus/usb/devices/1-3.2.1
//	base path:  /sys/bus/usb/devices/
//	root-servo:  1-3.2.1
//
// The alternative path to the same root servo is
// '/sys/bus/usb/devices/1-3.2/1-3.2.1/' where '1-3.2' is path to
// servo-hub. To extract path to servo-hub, remove last digit of the
// port where root servo connects to the servo-hub.
//
//	base path:  /sys/bus/usb/devices/
//	servo-hub:  1-3.2
//	root-servo: .1
//
// Later we will join only base path with servo-hub.
func (s *service) findServoHub(ctx context.Context, containerName, servoSerial string) (string, error) {
	rootServoPath, err := s.getRootServoPath(ctx, containerName, servoSerial)
	if err != nil {
		return "", errors.Annotate(err, "find servo hub").Err()
	}
	basePath, servoTail := filepath.Dir(rootServoPath), filepath.Base(rootServoPath)
	servoHubTail := strings.Split(servoTail, servoTailSplitter)
	s.logger.Println("Find Servo Hub: basePath: ", basePath, " servoTail: ", servoTail)
	fpth := filepath.Join(basePath, strings.Join(servoHubTail[:len(servoHubTail)-1], servoTailSplitter))
	s.logger.Println("hubPath:", fpth)
	return fpth, nil
}

// readDeviceInfo retrieves the ServoTopologyItem structure
// representing the servo for the passed devicePath
func (s *service) readDeviceInfo(ctx context.Context, containerName, devicePath string) *bols.ServoTopologyItem {
	var err error
	servo := &bols.ServoTopologyItem{
		SysfsPath: devicePath,
	}
	servo.Serial, err = s.readServoFs(ctx, containerName, devicePath, serialNumberFileName)
	if err != nil {
		s.logger.Println("Read Device Serial Info error: ", err)
	}
	vidpid, err := s.fsReadVidPid(ctx, containerName, devicePath)
	if err != nil {
		s.logger.Println("Read Device VidPid Info error: ", err)
	}
	if servo.Type, err = convertVidPidToServoType(vidpid); err != nil {
		s.logger.Println("Read Device Type Info error: ", err)
	}
	servo.UsbHubPort, err = s.readServoFs(ctx, containerName, devicePath, servoHubFileName)
	if err != nil {
		s.logger.Println("Read Device UsbHubPort Info error: ", err)
	}
	servo.FwVersion, err = s.readServoFs(ctx, containerName, devicePath, configurationFileName)
	if err != nil {
		s.logger.Println("Read Device FwVersion Info error: ", err)
	}
	servo.SysfsProduct, err = s.readServoFs(ctx, containerName, devicePath, productFileName)
	if err != nil {
		s.logger.Println("Read Device SysfsProduct Info error: ", err)
	}
	return servo
}

// Read servo information from a file contained within file-system
// path to servo. filename is the name of the file from which the
// information is to be read. servoPath is the complete path to the
// directory that contains servo details.
func (s *service) readServoFs(ctx context.Context, containerName, servoPath string, filename string) (string, error) {
	fullPath := filepath.Join(servoPath, filename)
	c, err := dockerClient(ctx, containerName)
	if err != nil {
		return "", errors.Annotate(err, "read servo file %s", fullPath).Err()
	}
	args := []string{"cat", fullPath}
	v, _, err := containerExecCmd(ctx, c, containerName, args, 20*time.Second)
	if err != nil {
		return "", errors.Annotate(err, "read servo file %s", fullPath).Err()
	}
	// no need to check empty string here as to have empty value is ok here.
	return string(v), nil

}

// Read the vendor ID and product ID files from servo location on file
// system.
func (s *service) fsReadVidPid(ctx context.Context, containerName, servoPath string) (string, error) {
	vid, err := s.readServoFs(ctx, containerName, servoPath, vendorIdFileName)
	if err != nil {
		return "", errors.Annotate(err, "fs read vid pid: could not read %q from %q", vendorIdFileName, servoPath).Err()
	}
	pid, err := s.readServoFs(ctx, containerName, servoPath, productIdFileName)
	if err != nil {
		return "", errors.Annotate(err, "fs read vid pid: could not read %q from %q", productIdFileName, servoPath).Err()
	}
	return fmt.Sprintf("%s:%s", vid, pid), nil
}

// Get the value of servo type based on the a fixed map of vid-pid to
// serial type string.
func convertVidPidToServoType(vidPid string) (string, error) {
	if vidPid == "" {
		return "", errors.Reason("convert vid pid to servo type: vidPid is empty").Err()
	}
	deviceType, ok := vidPidServoTypes[vidPid]
	if !ok {
		return "", errors.Reason("convert vid pid to servo type: servo type for vidPid %q does not exist", vidPid).Err()
	}
	return deviceType, nil
}
