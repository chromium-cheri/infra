// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package btpeer

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/log"
)

// TempBootIntoPartition temporarily boots into a specific partition.
func TempBootIntoPartition(ctx context.Context, runner components.Runner, partition string) error {
	bootPart, err := GetFSWithLabel(ctx, runner, partition)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to find boot partition device").Err()
	}

	bootPartNumber, err := getPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to get boot partition number").Err()
	}

	// Reboot syscall on raspberry pi allows an argument to specify which partition to
	// "try" to boot from on the next boot.
	cmd := fmt.Sprintf("reboot %d &", bootPartNumber)
	if _, err := runner(ctx, time.Minute, cmd); err != nil {
		return errors.Annotate(err, "set tmp boot partition: failed to reboot from partition %d", bootPartNumber).Err()
	}

	log.Debugf(ctx, "Waiting %s for host to start rebooting before reconnecting", 10*time.Second)
	time.Sleep(10 * time.Second)
	if err := cros.WaitUntilSSHable(ctx, 5*time.Minute, 10*time.Second, runner, log.Get(ctx)); err != nil {
		return errors.Annotate(err, "set tmp boot partition: device did not come back up after temp booting into partition").Err()
	}

	// Verify after rebooting that we're booted into the expected partition
	if dev, err := getMountDeviceForPath(ctx, runner, "/boot/"); err != nil {
		return errors.Annotate(err, "set temp bot partition: failed to get current boot device.").Err()
	} else if dev != bootPart {
		return errors.Reason("set perm boot partition: failed to verify boot partition, got %q, expected %q.", dev, bootPart).Err()
	}
	return nil
}

// PermBootIntoPartition sets a partition as the permenent boot partition.
func PermBootIntoPartition(ctx context.Context, runner components.Runner, recoveryLabel, bootLabel string, rebootTime time.Duration) error {
	recoveryPart, err := GetFSWithLabel(ctx, runner, recoveryLabel)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find BOOT_B partition").Err()
	}

	bootPart, err := GetFSWithLabel(ctx, runner, bootLabel)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find BOOT_A partition").Err()
	}

	bootPartNumber, err := getPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get BOOT_A partition number").Err()
	}

	// Ensure that the partition that we're setting as the perm partition is the one we're
	// currently booted into so there's no risk of booting into the wrong partition.
	if dev, err := getMountDeviceForPath(ctx, runner, "/boot/"); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get current boot device.").Err()
	} else if dev != bootPart {
		return errors.Reason("set perm boot partition: cannot change boot partition, booted into %q, expected %q.", dev, bootPart).Err()
	}

	imgBootMount, err := MountDevice(ctx, runner, recoveryPart)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to mount image boot partition").Err()
	}

	tryBootText := fmt.Sprintf("[all]\ntryboot_a_b=1\nboot_partition=%d", bootPartNumber)
	filePath := imgBootMount + "/autoboot.txt"
	cmd := fmt.Sprintf("cat > %s <<\"EOF\"\n%s\nEOF", filePath, tryBootText)
	if _, err := runner(ctx, time.Minute, "sudo", "bash", "-c", cmd); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to write autoboot.txt file").Err()
	}

	// Reboot syscall on raspberry pi allows an argument to specify which partition to
	// "try" to boot from on the next boot.
	if _, err := runner(ctx, time.Minute, "reboot &"); err != nil {
		return errors.Annotate(err, "set tmp boot partition: failed to reboot from partition %d", bootPartNumber).Err()
	}

	log.Debugf(ctx, "Waiting %s for host to start rebooting before reconnecting", 10*time.Second)
	time.Sleep(10 * time.Second)
	if err := cros.WaitUntilSSHable(ctx, rebootTime, 10*time.Second, runner, log.Get(ctx)); err != nil {
		return errors.Annotate(err, "set tmp boot partition: device did not come back up after temp booting into partition").Err()
	}

	// Verify after rebooting that we're booted into the expected partition
	if dev, err := getMountDeviceForPath(ctx, runner, "/boot/"); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get current boot device.").Err()
	} else if dev != bootPart {
		return errors.Reason("set perm boot partition: failed to verify boot partition, got %q, expected %q.", dev, bootPart).Err()
	}
	return nil
}
