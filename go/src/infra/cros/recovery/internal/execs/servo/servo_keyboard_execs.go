package servo

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	isImageSupportCmd = "hash dfu-programmer"
)

// isServoKeyboardImageSupportedExec check if servo keyboard map supported on DUT.
func isServoKeyboardImageSupportedExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.ResourceName)
	_, err := r(ctx, isImageSupportCmd)
	if err != nil {
		return errors.Annotate(err, "servo keyboard image supported").Err()
	}
	return nil
}

// initUSBKeyboardExec initialize the usb
func initUSBKeyboardExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	_, err := ServodCallSet(ctx, args, "init_usb_keyboard", "on")
	if err != nil {
		return errors.Annotate(err, "init usb keyboard").Err()
	}
	return nil
}

const (
	usbPresentDelay        = 1
	lsUSBCmdATMEL          = "lsusb -d 03eb:"
	expectedKeyboardOutput = "LUFA Keyboard Demo"
)

// isServoKeyboardPresentExec verifies if servo keyboard is present on the host
//
// The keyboard will be detected as USB device on the host with name:
// 'Atmel Corp. LUFA Keyboard Demo Application'
func isServoKeyboardPresentExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	time.Sleep(usbPresentDelay)
	r := args.NewRunner(args.ResourceName)
	output, err := r(ctx, lsUSBCmdATMEL)
	if err != nil {
		return errors.Annotate(err, "servo keboard present").Err()
	}
	log.Debug(ctx, "got the result: %s", output)
	if !strings.Contains(output, expectedKeyboardOutput) {
		return errors.Reason("servo keyboard present: cannot find %s in the output", expectedKeyboardOutput).Err()
	}
	return nil
}

const (
	servoUSBKeyboardWakableCmd = "lsusb -vv -d 03eb:2042"
	expectedWakeCmdOutput      = "Remote Wakeup"
)

// isServoUSBWakeCapableExec checks if servo USB keyboard can wake the DUT from S3/S0ix.
//
// Run lsusb -vv -d SERVO_USB_KBD_DEV_ID and check if the keyboard has wake capability.
func isServoUSBWakeCapableExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.ResourceName)
	output, err := r(ctx, servoUSBKeyboardWakableCmd)
	if err != nil {
		return errors.Annotate(err, "servo usb wake capable").Err()
	}
	if !strings.Contains(output, expectedWakeCmdOutput) {
		return errors.Reason("servo usb wake capable: cannot find %s in the output", expectedWakeCmdOutput).Err()
	}
	return nil
}

func init() {
	execs.Register("cros_is_servo_keyboard_image_supported", isServoKeyboardImageSupportedExec)
	execs.Register("cros_init_usb_keyboard", initUSBKeyboardExec)
	execs.Register("cros_is_servo_keyboard_present", isServoKeyboardPresentExec)
	execs.Register("cros_is_servo_usb_wake_capable", isServoUSBWakeCapableExec)
}
