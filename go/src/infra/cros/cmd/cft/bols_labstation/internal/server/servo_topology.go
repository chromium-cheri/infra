// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"bytes"
	"context"
	"os/exec"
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
)

// runCommand runs a command and returns its output.
func runCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, errors.Annotate(err, "run command %q with args %q failed, stderr: %s", command, args, stderr.String()).Err()
	}
	return bytes.TrimSpace(stdout.Bytes()), nil
}

// getRootServoPath gets the path of root servo on servo host.
func (s *service) getRootServoPath(ctx context.Context, servoSerial string) (string, error) {
	out, err := runCommand(ctx, time.Minute, "servodtool", "device", "-s", servoSerial, "usb-path")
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
func (s *service) allSerialFilePaths(ctx context.Context, servoSerial string) ([]string, error) {
	servoHub, err := s.findServoHub(ctx, servoSerial)
	s.logger.Println("servoHub for ", servoSerial, " ", servoHub)
	if err != nil {
		return nil, errors.Annotate(err, "all serial file paths").Err()
	}
	// Find all serial files of devices under servo-hub. Each device
	// has to have a serial number.
	v, err := runCommand(ctx, time.Minute, "find", servoHub+"/", "-name", "serial")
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
func (s *service) findServoHub(ctx context.Context, servoSerial string) (string, error) {
	rootServoPath, err := s.getRootServoPath(ctx, servoSerial)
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
func (s *service) readDeviceInfo(ctx context.Context, devicePath string) *bols.ServoTopologyItem {
	var err error
	servo := &bols.ServoTopologyItem{
		SysfsPath: devicePath,
	}
	servo.Serial, err = s.readServoFs(ctx, devicePath, serialNumberFileName)
	if err != nil {
		s.logger.Println("Read Device Info error: ", err)
	}

	return servo
}

// Read servo information from a file contained within file-system
// path to servo. filename is the name of the file from which the
// information is to be read. servoPath is the complete path to the
// directory that contains servo details.
func (s *service) readServoFs(ctx context.Context, servoPath string, filename string) (string, error) {
	fullPath := filepath.Join(servoPath, filename)
	v, err := runCommand(ctx, 20*time.Second, "cat", fullPath)
	if err != nil {
		return "", errors.Annotate(err, "read servo file %s", fullPath).Err()
	}
	// no need to check empty string here as to have empty value is ok here.
	return string(v), nil
}
