// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package btpeer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/btpeer"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/wifirouter/ssh"
)

// enableInitrdExec enables initrd on the btpeer.
func enableInitrdExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// Enable building initrd images in the kernel.
	if err := addOptionToConfig(ctx, runner, "/etc/default/raspberrypi-kernel", "INITRD=Yes"); err != nil {
		return errors.Annotate(err, "enable initrd: failed to enable initrd building on Raspberry Pi").Err()
	}

	if err := buildInitrd(ctx, runner); err != nil {
		return errors.Annotate(err, "enable initrd: failed to build initial initrd image").Err()
	}

	// Tell the kernel to use initrd image that we just built and renamed.
	if err := addOptionToConfig(ctx, runner, "/boot/config.txt", "initramfs initrd.img followkernel"); err != nil {
		return errors.Annotate(err, "enable initrd: failed to build initial initrd image").Err()
	}

	argsMap := info.GetActionArgs(ctx)
	rebootTime := argsMap.AsDuration(ctx, "wait_reboot", 300, time.Second)
	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, rebootTime); err != nil {
		return errors.Annotate(err, "enable initrd: failed to reboot btpeer").Err()
	}

	// Check that we find initrd messages in the dmesg after rebooting.
	if _, err := runner.Run(ctx, 30*time.Second, "dmesg -T | grep \"initrd\""); err != nil {
		return errors.Annotate(err, "enable initrd: failed to verify initrd is enabled on device after reboot").Err()
	}

	return nil
}

// disableInitrdExec disables initrd/initramfs on the btpeer.
func disableInitrdExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// Remove initramfs line from boot config.
	if err := removeOptionFromConfig(ctx, runner, "/boot/config.txt", "initramfs initrd.img followkernel"); err != nil {
		return errors.Annotate(err, "disable initrd: failed to build initial initrd image").Err()
	}

	argsMap := info.GetActionArgs(ctx)
	rebootTime := argsMap.AsDuration(ctx, "wait_reboot", 300, time.Second)
	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, rebootTime); err != nil {
		return errors.Annotate(err, "disable initr: failed to reboot btpeer").Err()
	}

	// Check that the initrd message is not in dmesg.
	if _, err := runner.Run(ctx, 30*time.Second, "dmesg -T | grep \"initrd\""); err == nil {
		return errors.Annotate(err, "disable initrd: failed to verify initrd is disabled on device after reboot").Err()
	}

	return nil
}

// buildInitrd builds a new /boot/initrd.img image.
func buildInitrd(ctx context.Context, runner ssh.Runner) error {
	const buildCmd = "update-initramfs -v -c -k $(uname -r)"
	if _, err := runner.Run(ctx, 2*time.Minute, buildCmd); err != nil {
		return errors.Annotate(err, "build initrd: failed to re-create initrd.img").Err()
	}

	const copyCmd = `cp "/boot/initrd.img-$(uname -r)" /boot/initrd.img`
	if _, err := runner.Run(ctx, time.Minute, copyCmd); err != nil {
		return errors.Annotate(err, "build initrd: failed to copy initrd.img").Err()
	}
	return nil
}

// addOptionToConfig appends a single line option to a config file.
func addOptionToConfig(ctx context.Context, runner ssh.Runner, filePath string, option string) error {
	// Check if line with option exists.
	existsCmd := fmt.Sprintf("cat %q | grep -Fx %q", filePath, option)
	if out, err := runner.Run(ctx, 30*time.Second, existsCmd); err == nil && strings.TrimSpace(out) != "" {
		// Option already exists.
		return nil
	}

	// Enable building initrd images in the kernel.
	optionCmd := fmt.Sprintf("'echo %q >> %q'", option, filePath)
	if _, err := runner.Run(ctx, 30*time.Second, "bash", "-c", optionCmd); err != nil {
		return errors.Annotate(err, "add config option: failed to write %q to file %q", option, filePath).Err()
	}
	return nil
}

// removeOptionFromConfig removes any matching lines from a config file.
func removeOptionFromConfig(ctx context.Context, runner ssh.Runner, filePath string, option string) error {
	// Check if line with option exists.
	existsCmd := fmt.Sprintf("cat %q | grep -Fx %q", filePath, option)
	if out, err := runner.Run(ctx, 30*time.Second, existsCmd); err != nil || strings.TrimSpace(out) == "" {
		// Option not found, nothing to do.
		return nil
	}

	optionCmd := fmt.Sprintf("sed -i '/^%s$/d' %s", option, filePath)
	if _, err := runner.Run(ctx, 30*time.Second, optionCmd); err != nil {
		return errors.Annotate(err, "remove config option: failed to remove line %q to file %q", option, filePath).Err()
	}
	return nil
}

func init() {
	execs.Register("btpeer_enable_initrd", enableInitrdExec)
	execs.Register("btpeer_disable_initrd", disableInitrdExec)
}
