// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/servo/topology"
	"infra/cros/recovery/internal/localtlw/servod"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// This is command to check whether the 'print' option for servo
	// updater utility is available on the servo host. This option was
	// added in R90.
	servoUpdaterPrintCheckCMD = "servo_updater --help | grep print"

	// This is the command to get servo firmware version for requested
	// board and channel.
	latestVersionCMD = "servo_updater -p -b %q -c %s | grep firmware"

	// This character separates out the fields from the output of
	// servo updater command line utility
	servoUpdaterOutputSplitter = ":"

	// This command fetches the path to the latest available firmware
	// on host.
	latestFirmwareVersionCMD = "realpath /usr/share/servo_updater/firmware/%s.bin"
)

// The base type for all factories that create specialized servo
// updater instances. This is used for populating a map of these
// specialized servo firmware update factories
type servoFirmwareUpdaterFactory interface {
	Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker
}

// Map of the factories for different types of servo firmware updaters.
var ServoFirmwareUpdaterFactories = make(map[string]servoFirmwareUpdaterFactory)

func init() {
	ServoFirmwareUpdaterFactories[topology.SERVO_SWEETBERRY_TYPE] = sweetberryFirmwareUpdaterFactory{}
	ServoFirmwareUpdaterFactories[topology.SERVO_C2D2_TYPE] = C2D2FirmwareUpdaterFactory{}
	ServoFirmwareUpdaterFactories[topology.SERVO_SERVO_MICRO_TYPE] = ServoMicroFirmwareUpdaterFactory{}
	ServoFirmwareUpdaterFactories[topology.SERVO_V4P1_TYPE] = ServoV4p1FirmwareUpdaterFactory{}
	ServoFirmwareUpdaterFactories[topology.SERVO_V4_TYPE] = ServoV4FirmwareUpdaterFactory{}
}

// GetUSBDrivePathOnDut finds and returns the path of USB drive on a DUT.
func GetUSBDrivePathOnDut(ctx context.Context, args *execs.RunArgs) (string, error) {
	// switch USB on servo multiplexer to the DUT-side
	if _, err := ServodCallSet(ctx, args, servod.ImageUsbkeyDirection, servod.ImageUsbkeyTowardsDUT); err != nil {
		return "", errors.Annotate(err, "get usb drive path on dut: could not switch USB to DUT").Err()
	}
	// A detection delay is required when attaching this USB drive to DUT
	time.Sleep(usbDetectionDelay * time.Second)
	r := args.Access.Run(ctx, args.DUT.Name, "ls /dev/sd[a-z]")
	if r.ExitCode == 0 {
		for _, p := range strings.Split(strings.TrimSpace(r.Stdout), "\n") {
			cmd := fmt.Sprintf(". /usr/share/misc/chromeos-common.sh; get_device_type %s", p)
			newResult := args.Access.Run(ctx, args.DUT.Name, cmd)
			if newResult.ExitCode != 0 {
				return "", errors.Reason("get usb drive path on dut: could not check %q", p).Err()
			}
			if strings.TrimSpace(newResult.Stdout) == "USB" {
				fdiskResult := args.Access.Run(ctx, args.DUT.Name, fmt.Sprintf("fdisk -l %s", p))
				if fdiskResult.ExitCode == 0 {
					return p, nil
				} else {
					log.Debug(ctx, "Get USB-drive path on dut: checked candidate usb drive path %q and found it incorrect.", p)
				}
			}
		}
		log.Debug(ctx, "Get USB-drive path on dut: did not find any valid USB drive path on the DUT.")
	}
	return "", errors.Reason("get usb drive path on dut: did not find any USB Drive connected to the DUT as we checked that DUT is up").Err()
}

// Interface to represent all servo updater checkers.
type ServoUpdateChecker interface {
	NeedsUpdate(context.Context, execs.Runner, bool, tlw.ServoFirmwareChannel) bool
}

// Interface to represent all instances that define their own Board
// strings.
type servoBoardGetter interface {
	Board() string
}

// Interface to allow each concrete servo updater to supply its own
// check about whether custom verifier exists.
type customVerifierGetter interface {
	customVerifierExists() bool
}

// The base type that will be used in all specialized servo firmware
// updaters.
type BaseServoFirmwareUpdater struct {
	// this will be defined by each implementation of servo updater.
	boardGetter servoBoardGetter
	// this can potentially be over-ridden in each implementation of
	// servo updater, though a default implementation has been
	// provided.
	customVerifier       customVerifierGetter
	DUT                  *tlw.Dut
	Device               *topology.ConnectedServo
	updaterAcceptChannel bool
}

// Construct an instance of BaseServoFirmwareUpdater. The structure
// constructed here contains 'nil' boardGetter. This method will be
// used during creating specialized updaters, which will then also
// supply an implementation of the boardGetter, thus completing the
// whole implementation.
func NewBaseServoFirmwareUpdater(host *tlw.Dut, device *topology.ConnectedServo) BaseServoFirmwareUpdater {
	u := BaseServoFirmwareUpdater{
		DUT:    host,
		Device: device,
	}
	u.customVerifier = &u
	return u
}

// Checks whether the servo update is required. Over-ride this method
// if the method customVerifierExists gets overridden in any
// specialized servo firmware updater.
func (b BaseServoFirmwareUpdater) NeedsUpdate(ctx context.Context, runner execs.Runner, ignoreVersion bool, channel tlw.ServoFirmwareChannel) bool {
	return b.Device.Serial() != "" && b.DUT.SetupType != tlw.DUTSetupTypeLabstation && b.customVerifierExists() && (ignoreVersion || b.isVersionOutdated(ctx, runner, channel))
}

// Check whether the servo version is outdated or not.
func (b BaseServoFirmwareUpdater) isVersionOutdated(ctx context.Context, runner execs.Runner, channel tlw.ServoFirmwareChannel) bool {
	// TODO: complete this logic
	currentVersion := b.Device.Version()
	log.Debug(ctx, "Is Version Outdated: current version is %q", currentVersion)
	if currentVersion == "" {
		return true
	}
	latestVersion := b.latestVersion(ctx, runner, channel)
	log.Debug(ctx, "Is Version Outdated: latest version is %q", latestVersion)
	// In LABPACK, if latestVersion is empty, we raise an
	// exception. However, we really only care whether latest version
	// available (i.e. is non-empty string), so that we can compare it
	// with current version.
	return currentVersion != latestVersion
}

func (b BaseServoFirmwareUpdater) latestVersion(ctx context.Context, runner execs.Runner, channel tlw.ServoFirmwareChannel) string {
	_, err := runner(ctx, servoUpdaterPrintCheckCMD)
	if err == nil && channel != "" {
		b.updaterAcceptChannel = true
		return b.latestVersionFromUpdater(ctx, runner, channel)
	}
	b.updaterAcceptChannel = false
	return b.latestVersionFromBinary(ctx, runner)
}

func (b BaseServoFirmwareUpdater) latestVersionFromUpdater(ctx context.Context, runner execs.Runner, channel tlw.ServoFirmwareChannel) string {
	result, err := runner(ctx, fmt.Sprintf(latestVersionCMD, b.boardGetter.Board(), strings.ToLower(string(channel))))
	if err == nil {
		resultComponents := strings.Split(result, servoUpdaterOutputSplitter)
		if len(resultComponents) == 2 {
			return strings.TrimSpace(resultComponents[len(resultComponents)-1])
		}
	}
	return ""
}

func (b BaseServoFirmwareUpdater) latestVersionFromBinary(ctx context.Context, runner execs.Runner) string {
	version := ""
	r, err := runner(ctx, fmt.Sprintf(latestFirmwareVersionCMD, b.boardGetter.Board()))
	if err == nil && len(r) > 0 {
		version = strings.TrimSpace(filepath.Base(strings.TrimSuffix(r, filepath.Ext(r))))
	}
	log.Debug(ctx, "Latest Version From Binary %q", version)
	return version
}

// Custom verifier to block update from proceeding. This will need to
// be over-ridden in any specialized servo firmware updaters if the
// corresponding servo board needs special checks.
func (b BaseServoFirmwareUpdater) customVerifierExists() bool {
	return true
}

/*
SERVO_UPDATERS = {
        topology_constants.ST_V4_TYPE: UpdateServoV4Fw,
}
*/

// Servo firmware updater for ServoV4 servo type. This satisfies the
// ServoUpdateChecker interface through the embedded structure
type ServoV4FirmwareUpdater struct {
	BaseServoFirmwareUpdater
}

// Return the board-type for ServoV4 servo. This method is required to
// complete the implementation of servoBoardGetter interface.
func (f ServoV4FirmwareUpdater) Board() string {
	return topology.SERVO_V4_TYPE
}

// Factory for creating ServoV4 firmware updater.
type ServoV4FirmwareUpdaterFactory struct {
}

// Create and return an instance of ServoV4FirmwareUpdater. This
// method is a part of the ServoFirmwareUpdaterFactory interface.
func (f ServoV4FirmwareUpdaterFactory) Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker {
	u := ServoV4FirmwareUpdater{BaseServoFirmwareUpdater: NewBaseServoFirmwareUpdater(host, device)}
	u.boardGetter = &u
	return u
}

// Servo firmware updater for ServoV4p1 servo type. This satisfies the
// ServoUpdateChecker interface through the embedded structure
type ServoV4p1FirmwareUpdater struct {
	BaseServoFirmwareUpdater
}

// Return the board-type for ServoV4p1 servo. This method is required
// to complete the implementation of servoBoardGetter interface.
func (f ServoV4p1FirmwareUpdater) Board() string {
	return topology.SERVO_V4P1_TYPE
}

// Factory for creating ServoV4p1 firmware updater.
type ServoV4p1FirmwareUpdaterFactory struct {
}

// Create and return an instance of ServoV4p1FirmwareUpdater. This
// method is a part of the ServoFirmwareUpdaterFactory interface.
func (f ServoV4p1FirmwareUpdaterFactory) Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker {
	u := ServoV4p1FirmwareUpdater{BaseServoFirmwareUpdater: NewBaseServoFirmwareUpdater(host, device)}
	u.boardGetter = &u
	return u
}

// Servo firmware updater for ServoMicro servo type. This satisfies
// the ServoUpdateChecker interface through the embedded structure
type ServoMicroFirmwareUpdater struct {
	BaseServoFirmwareUpdater
}

// Return the board-type for ServoMicro servo. This method is required
// to complete the implementation of servoBoardGetter interface.
func (f ServoMicroFirmwareUpdater) Board() string {
	return topology.SERVO_SERVO_MICRO_TYPE
}

// Factory for creating ServoMicro firmware updater.
type ServoMicroFirmwareUpdaterFactory struct {
}

// Create and return an instance of ServoMicroFirmwareUpdater. This
// method is a part of the ServoFirmwareUpdaterFactory interface.
func (f ServoMicroFirmwareUpdaterFactory) Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker {
	u := ServoMicroFirmwareUpdater{BaseServoFirmwareUpdater: NewBaseServoFirmwareUpdater(host, device)}
	u.boardGetter = &u
	return u
}

// Servo firmware updater for C2D2 servo type. This satisfies
// the ServoUpdateChecker interface through the embedded structure
type C2D2FirmwareUpdater struct {
	BaseServoFirmwareUpdater
}

// Return the board-type for C2D2 servo. This method is required
// to complete the implementation of servoBoardGetter interface.
func (f C2D2FirmwareUpdater) Board() string {
	return topology.SERVO_C2D2_TYPE
}

// Factory for creating C2D2 firmware updater.
type C2D2FirmwareUpdaterFactory struct {
}

// Create and return an instance of C2D2FirmwareUpdater. This
// method is a part of the ServoFirmwareUpdaterFactory interface.
func (f C2D2FirmwareUpdaterFactory) Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker {
	u := C2D2FirmwareUpdater{BaseServoFirmwareUpdater: NewBaseServoFirmwareUpdater(host, device)}
	u.boardGetter = &u
	return u
}

// Servo firmware updater for sweetberry servo type. This satisfies
// the ServoUpdateChecker interface through the embedded structure
type SweetberryFirmwareUpdater struct {
	BaseServoFirmwareUpdater
}

// Return the board-type for sweetberry servo. This method is required
// to complete the implementation of servoBoardGetter interface.
func (f SweetberryFirmwareUpdater) Board() string {
	return topology.SERVO_SWEETBERRY_TYPE
}

// Factory for creating sweetberry firmware updater.
type sweetberryFirmwareUpdaterFactory struct {
}

// Create and return an instance of SweetberryFirmwareUpdater. This
// method is a part of the ServoFirmwareUpdaterFactory interface.
func (f sweetberryFirmwareUpdaterFactory) Create(host *tlw.Dut, device *topology.ConnectedServo) ServoUpdateChecker {
	u := SweetberryFirmwareUpdater{BaseServoFirmwareUpdater: NewBaseServoFirmwareUpdater(host, device)}
	u.boardGetter = &u
	return u
}
