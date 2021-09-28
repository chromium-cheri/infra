// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros"
	"infra/cros/recovery/internal/localtlw/servod"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// Time between an usb disk plugged-in and detected in the system.
	usbDetectionDelay = 5

	// The prefix of the badblocks command for verifying USB
	// drives. The USB-drive path will be attached to it when
	// badblocks needs to be executed on a drive.
	badBlocksCommandPrefix = "badblocks -w -e 100 -b 4096 -t random %s"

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
	ST_V4_TYPE          = "servo_v4"
	ST_V4P1_TYPE        = "servo_v4p1"
	ST_CR50_TYPE        = "ccd_cr50"
	ST_C2D2_TYPE        = "c2d2"
	ST_SERVO_MICRO_TYPE = "servo_micro"
	ST_SWEETBERRY_TYPE  = "sweetberry"
)

// Mapping of various vid-pid values to servo types.
var vidPidServoTypes = map[string]string{
	"18d1:501b": ST_V4_TYPE,
	"18d1:520d": ST_V4P1_TYPE,
	"18d1:5014": ST_CR50_TYPE,
	"18d1:501a": ST_SERVO_MICRO_TYPE,
	"18d1:5041": ST_C2D2_TYPE,
	"18d1:5020": ST_SWEETBERRY_TYPE,
}

// NOTE: That is just fake execs for local testing during developing.
// TODO(otabek@): Replace with real execs.

func servodInitActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	req := &tlw.InitServodRequest{
		Resource: args.DUT.Name,
		Options:  defaultServodOptions,
	}
	if err := args.Access.InitServod(ctx, req); err != nil {
		return errors.Annotate(err, "init servod").Err()
	}
	return nil
}

func servodStopActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if err := args.Access.StopServod(ctx, args.DUT.Name); err != nil {
		return errors.Annotate(err, "stop servod").Err()
	}
	return nil
}

func servodRestartActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if err := servodStopActionExec(ctx, args, actionArgs); err != nil {
		log.Debug(ctx, "Servod restart: fail stop servod. Error: %s", err)
	}
	if err := servodInitActionExec(ctx, args, actionArgs); err != nil {
		return errors.Annotate(err, "restart servod").Err()
	}
	return nil
}

func servoDetectUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	res, err := ServodCallGet(ctx, args, "image_usbkey_dev")
	if err != nil {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Annotate(err, "servo detect usb key: could not obtain usb path on servo: %q", err).Err()
	} else if res.Value.GetString_() == "" {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Reason("servo detect usb key: the path to usb drive is empty").Err()
	}
	servoUsbPath := res.Value.GetString_()
	log.Debug(ctx, "Servo Detect USB-Key: USB-key path: %s.", servoUsbPath)
	r := args.Access.Run(ctx, args.DUT.ServoHost.Name, fmt.Sprintf("fdisk -l %s", servoUsbPath))
	if r.ExitCode != 0 {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		log.Debug(ctx, "Servo Detect USB-Key: fdisk command did not succeed, exit code %q.", r.ExitCode)
		return errors.Reason("servo detect usb key: could not determine whether %q is a valid usb path", servoUsbPath).Err()
	}
	if args.DUT.ServoHost.UsbkeyState == tlw.HardwareStateNeedReplacement {
		// This device has been marked for replacement. A further
		// audit action is required to correct this.
		log.Debug(ctx, "Servo Detect USB-Key: device marked for replacement.")
	} else {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNormal
	}
	return nil
}

func runCheckOnHost(ctx context.Context, args *execs.RunArgs, resourceName string, usbPath string) (tlw.HardwareState, error) {
	command := fmt.Sprintf(badBlocksCommandPrefix, usbPath)
	log.Debug(ctx, "Run Check On Host: Executing %q", command)
	// The execution timeout for this audit job is configured at the
	// level of the action. So the execution of this command will be
	// bound by that.
	r := args.Access.Run(ctx, resourceName, command)
	switch r.ExitCode {
	case 0:
		// TODO(vkjoshi@): recheck if this is required, or does stderr need to be examined.
		if len(strings.TrimSpace(r.Stdout)) > 0 {
			return tlw.HardwareStateNeedReplacement, nil
		}
		return tlw.HardwareStateNormal, nil
	case 124: // timeout
		return "", errors.Reason("run check on host: could not successfully complete check, error %q", r.Stderr).Err()
	case 127: // badblocks
		return "", errors.Reason("run check on host: could not successfully complete check, error %q", r.Stderr).Err()
	default:
		return tlw.HardwareStateNeedReplacement, nil
	}
}

func servoAuditUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	dutUsb := ""
	if cros.IsSSHable(ctx, args, args.DUT.Name) == nil {
		log.Debug(ctx, "Servo Audit USB Key: %q is reachable through SSH", args.DUT.Name)
		var err error = nil
		dutUsb, err = GetUSBDrivePathOnDut(ctx, args)
		if err != nil {
			log.Debug(ctx, "Servo Audit USB Key: could not determine USB-drive path on DUT: %q, error: %q. This is not critical. We will continue the audit by setting the path to empty string.", args.DUT.Name, err)
		}
	} else {
		log.Debug(ctx, "Servo Audit USB Key: continue audit from servo-host because DUT %q is not reachable through SSH", args.DUT.Name)
	}
	if dutUsb != "" {
		// DUT is reachable, and we found a USB drive on it.
		state, err := runCheckOnHost(ctx, args, args.DUT.Name, dutUsb)
		if err != nil {
			return errors.Reason("servo audit usb key: could not check DUT usb path %q", dutUsb).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	} else {
		// Either the DUT is not reachable, or it does not have a USB
		// drive attached to it.

		// This statement obtains the path of usb drive on
		// servo-host. It also switches the USB drive on servo
		// multiplexer to servo-host.
		result, err := ServodCallGet(ctx, args, servod.ImageUsbkeyDev)
		if err != nil {
			// A dependency has already checked that the Servo USB is
			// available. But here we again check that no errors
			// occurred while determining USB path, in case something
			// changed between execution of dependency, and this
			// operation.
			args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
			return errors.Annotate(err, "servo audit usb key: could not obtain usb path on servo: %q", err).Err()
		}
		servoUsbPath := strings.TrimSpace(result.Value.GetString_())
		if servoUsbPath == "" {
			args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
			log.Debug(ctx, "Servo Audit USB Key: cannot continue audit because the path to USB-Drive is empty")
			return errors.Reason("servo audit usb key: the path to usb drive is empty").Err()
		}
		state, err := runCheckOnHost(ctx, args, args.DUT.ServoHost.Name, servoUsbPath)
		if err != nil {
			log.Debug(ctx, "Servo Audit USB Key: error %q during audit of USB-Drive", err)
			return errors.Annotate(err, "servo audit usb key: could not check usb path %q on servo-host %q", servoUsbPath, args.DUT.ServoHost.Name).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	}
	return nil
}

// Verify that the first servo is present.
func servoVerifyRootPresent(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	var servoPath, servoSerial, servoType, servoHub string
	var err error
	if servoPath, err = getServoPath(ctx, args); err != nil {
		return errors.Annotate(err, "servo verify root present: could not determine path to servo on servohost").Err()
	}
	if servoSerial, err = getServoSerial(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "servo verify root present: could not determine servo serial number at servo path %q", servoPath).Err()
	}
	if servoType, err = getServoType(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "servo verify root present: could not determine the servo type at servo path %q", servoPath).Err()
	}
	if servoHub, err = getServoHub(ctx, args, servoPath); err != nil {
		return errors.Annotate(err, "servo verify root present: could not determine servo hub at servo path %q", servoPath).Err()
	}
	log.Info(ctx, "servo verify root present: success: servoSerial %q, servoType %q, servoHub %q", servoSerial, servoType, servoHub)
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
		return "", errors.Annotate(err, "get servo type: could not determine vid-pod").Err()
	}
	// if vidPid can be obtained without any error, it will never be
	// an empty string. So we don't need to handle the case of empty
	// vidPid.
	if servoType, ok = vidPidServoTypes[vidPid]; ok == false {
		return "", errors.Reason("get servo type: could not determine the servo type for vidPid %q", vidPid).Err()
	}
	return servoType, nil
}

func init() {
	execs.Register("servo_host_servod_init", servodInitActionExec)
	execs.Register("servo_host_servod_stop", servodStopActionExec)
	execs.Register("servo_host_servod_restart", servodRestartActionExec)
	execs.Register("servo_detect_usbkey", servoDetectUSBKey)
	execs.Register("servo_audit_usbkey", servoAuditUSBKey)
	execs.Register("servo_verify_root_present", servoVerifyRootPresent)
}
