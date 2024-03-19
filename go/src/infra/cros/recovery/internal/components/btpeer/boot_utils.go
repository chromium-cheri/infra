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
//
// This is done by passing an additional argument to the "reboot" command which tells the system to
// use a different partition on next boot. This is temporary and only applies to the next boot.
func TempBootIntoPartition(ctx context.Context, runner components.Runner, partition string) error {
	// Get the partition with the matching label.
	bootPart, err := GetFSWithLabel(ctx, runner, partition)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to find boot partition device").Err()
	}

	// Get the partition number of the filesystem that we want to boot from.
	bootPartNumber, err := getPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to get boot partition number").Err()
	}

	// Reboot the device from the requested partition.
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
//
// This is accomplished by writing a file "autoboot.txt" to the recovery partition which instructs the
// device as to which partition to boot from.
func PermBootIntoPartition(ctx context.Context, runner components.Runner, recoveryLabel, bootLabel string, rebootTime time.Duration) error {
	// Get the recovery partition which houses the autoboot.txt file.
	recoveryPart, err := GetFSWithLabel(ctx, runner, recoveryLabel)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find %q partition", recoveryLabel).Err()
	}

	bootPart, err := GetFSWithLabel(ctx, runner, bootLabel)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find %q partition", bootLabel).Err()
	}

	bootPartNumber, err := getPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get partition number for partition: %q", bootPart).Err()
	}

	// Ensure that the partition that we're setting as the perm partition is the one we're
	// currently booted into so there's no risk of booting into the wrong partition.
	if dev, err := getMountDeviceForPath(ctx, runner, "/boot/"); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get current boot device.").Err()
	} else if dev != bootPart {
		return errors.Reason("set perm boot partition: cannot change boot partition, booted into %q, expected %q.", dev, bootPart).Err()
	}

	// Mount the recovery device so we can write the autoboot.txt file.
	imgBootMount, err := MountDevice(ctx, runner, recoveryPart)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to mount image boot partition").Err()
	}

	// Write the current boot partition to autoboot.txt to ensure we will reboot from this partition on next restart.
	tryBootText := fmt.Sprintf("[all]\ntryboot_a_b=1\nboot_partition=%d", bootPartNumber)
	filePath := imgBootMount + "/autoboot.txt"
	cmd := fmt.Sprintf("cat > %s <<\"EOF\"\n%s\nEOF", filePath, tryBootText)
	if _, err := runner(ctx, time.Minute, "sudo", "bash", "-c", cmd); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to write autoboot.txt file").Err()
	}

	// Reboot the device and ensure that we're using the correct partition.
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
