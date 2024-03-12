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

const (
	// rootASize is the size of the new A partition rootFS after  shrinking.
	rootASize int64 = 16e9 // 16Gb
	// bPartitionsSize is the combined space for the B root+boot partitions, this
	// is smaller than A to make sure that we can fit it all on a 32Gb SD card.
	bPartitionsSize int64 = 12e9 // 12 Gb
)

// copyInitrdUtils is a script that copies the required utilities into the initrd image when it
// is built so they are available to be used by the shrinkRootFSCmd script.
const copyInitrdUtils = `#!/bin/sh

# Required preamble for initramfs to load hook.
PREREQ=""

prereqs() {
    echo "$PREREQ"
}

case "$1" in
    prereqs)
        prereqs
        exit 0
    ;;
esac

# Get access to hook utilities
. /usr/share/initramfs-tools/hook-functions

copy_exec /usr/bin/partx /usr/bin
copy_exec /bin/lsblk /bin
copy_exec /sbin/dumpe2fs /sbin
copy_exec /sbin/e2fsck /sbin
copy_exec /sbin/findfs /sbin
copy_exec /sbin/parted /sbin
copy_exec /sbin/resize2fs /sbin
`

// shrinkRootFSCmd is a script that is run prior to mounting the rootFS so we can
// safely reduce its size.
const shrinkRootFSCmd = `#!/bin/sh

# Required preamble for initramfs to load hook.
PREREQ=""

prereqs() {
    echo "$PREREQ"
}

case "$1" in
    prereqs)
        prereqs
        exit 0
    ;;
esac

set -x

# Wait for device to be enumerated if it's not already.
COUNT=0
while [ -z "${ROOT_DEV}" ] && [ $COUNT -lt 15 ]; do
	ROOT_DEV=$(findfs "$ROOT")
	COUNT=$(( $COUNT + 1 ))
	sleep 1
done

DEVICE=$(lsblk -pno pkname "$ROOT_DEV")
PART_NUMBER=$(partx -rgo NR "$ROOT_DEV")

# Perform the fs resize.
e2fsck -y -v -f "$ROOT_DEV" || exit 1
resize2fs -f "$ROOT_DEV" 16G

# Get current device partitioning info.
PART_TEXT=$(parted "$DEVICE" unit B -m print || exit 1)
CURRENT_START=$(echo "$PART_TEXT" | grep ^$PART_NUMBER: | cut -f 2 -d: | tr -d B)
CURRENT_END=$(echo "$PART_TEXT" | grep ^$PART_NUMBER: | cut -f 3 -d: | tr -d B)
if [ -z $CURRENT_START ] || [ -z $CURRENT_END ]; then
	echo "Error getting current partition info"
	exit 1
fi

# Get the size of the new FS
FS_TEXT=$(dumpe2fs "$ROOT_DEV" || exit 1)
FS_SIZE=$(echo "$FS_TEXT" | grep "Block count" | tr -d ' ' | cut -f2 -d:)
FS_BLOCK_SIZE=$(echo "$FS_TEXT" | grep "Block size" | tr -d ' ' | cut -f2 -d:)
if [ -z $FS_SIZE ] || [ -z $FS_BLOCK_SIZE ]; then
	echo "Error getting file system info"
	exit 1
fi

NEW_END=$((CURRENT_START + FS_SIZE * FS_BLOCK_SIZE))
echo Yes | parted "$DEVICE" ---pretend-input-tty resizepart $PART_NUMBER ${NEW_END}B

# Verify that the fs is ok after shrinking, else return to original size.
e2fsck -y -f "$ROOT_DEV" || echo Yes | parted "$DEVICE" ---pretend-input-tty resizepart $PART_NUMBER ${CURRENT_END}B
`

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

// shrinkRootFSExec shrinks the root partition using a pre-mount hook that is executed
// prior to mounting the root partition.
func shrinkRootFSExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// Create a hook to copy CLI utilities into initrd image during build so it can be used by premount hok.
	const shrinkUtilsFile = "/etc/initramfs-tools/hooks/shrinkutils"
	if err := writeScript(ctx, runner, copyInitrdUtils, shrinkUtilsFile); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to create copy utility hook").Err()
	}

	// Create a hook to resize the partition before the rootfs is mounted.
	const resizePartitionFile = "/etc/initramfs-tools/scripts/init-premount/resizepart"
	if err := writeScript(ctx, runner, shrinkRootFSCmd, resizePartitionFile); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to create shrink hook").Err()
	}

	if err := buildInitrd(ctx, runner); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to build initial initrd image").Err()
	}

	// Remove the scripts now that we built the image so they're not included next time an image is built.
	if _, err := runner.Run(ctx, 30*time.Second, "rm", resizePartitionFile); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to remove resize hook").Err()
	}

	if _, err := runner.Run(ctx, 30*time.Second, "rm", shrinkUtilsFile); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to remove copy utilities hook").Err()
	}

	// Reboot device to run hook.
	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, 10*time.Minute); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to reboot device").Err()
	}

	// Finally, build a new image without the hooks (even though we will disable initrd later).
	if err := buildInitrd(ctx, runner); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to build initial initrd image").Err()
	}

	return nil
}

// hasRoomToPartition verifies that the device has enough unused space to create the A/B partitioning.
func hasRoomToPartitionExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	if usedFSSpace, err := btpeer.GetUsedFSSpace(ctx, runner, "/"); err != nil {
		return errors.Reason("has room to partition: failed to get current used bytes").Err()
	} else if usedFSSpace > rootASize {
		return errors.Reason("has room to partition: current file system %dB is too large to resize, need %dB", usedFSSpace, rootASize).Err()
	}

	helper, err := btpeer.NewPartitionHelperForPath(ctx, runner, "/")
	if err != nil {
		return errors.Annotate(err, "has room to partition: failed to create partition helper").Err()
	}

	freeSpace, err := helper.GetFreeSpace(ctx)
	if err != nil {
		return errors.Annotate(err, "has room to partition: failed to create partition helper").Err()
	}

	partitionSize, err := helper.GetPartitionSize(ctx, "/")
	if err != nil {
		return errors.Annotate(err, "has room to partition: failed to get current partition size").Err()
	}

	// Calculate final space available for the new partition.
	partitionSpace := partitionSize + freeSpace - rootASize
	if partitionSpace < bPartitionsSize {
		return errors.Reason("has room to partition: not enough room for new partitions, have %dB space available, want %dB", partitionSpace, bPartitionsSize).Err()
	}

	return nil
}

// hasStandardPartitioningExec checks that the device has the normal OS partition scheme consisting of
// 1 boot (fat32) and 1 rootfs (ext4) partition.
func hasStandardPartitioningExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	helper, err := btpeer.NewPartitionHelperForPath(ctx, runner, "/")
	if err != nil {
		return errors.Annotate(err, "has standard partitioning: failed to create partition helper").Err()
	}

	parts, err := helper.GetPartitionInfo(ctx, "%", true)
	if err != nil {
		return errors.Annotate(err, "has standard partitioning: failed to get partition info").Err()
	}

	if len(parts) != 2 {
		return errors.Reason("has standard partitioning: expected 2 partitions, got %d", len(parts)).Err()
	}
	if !strings.EqualFold(parts[0].Type, "fat32") {
		return errors.Reason("has standard partitioning: expected first partition type fat32, got %q", parts[0].Type).Err()
	}
	if !strings.EqualFold(parts[1].Type, "ext4") {
		return errors.Reason("has standard partitioning: expected second partition type ext4, got %q", parts[1].Type).Err()
	}

	return nil
}

// createPartitionsExec partitions the boot device for AB partitioning.
//
// Perquisites: hasStandardPartitioningExec.
func createPartitionsExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	helper, err := btpeer.NewPartitionHelperForPath(ctx, runner, "/")
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to create partition helper").Err()
	}

	// Get current boot/root devices and add labels.
	rootA, err := btpeer.GetMountDeviceForPath(ctx, runner, "/")
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to get current root device").Err()
	}

	bootA, err := btpeer.GetMountDeviceForPath(ctx, runner, "/boot/")
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to get current boot device").Err()
	}

	if err := btpeer.SetFAT32Label(ctx, runner, bootA, "BOOT_A"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	if err := btpeer.SetEXTLabel(ctx, runner, rootA, "ROOT_A"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	// Create new partitions and add labels.
	bootB, err := helper.CreateNewPrimaryPartitionBytes(ctx, "fat32", int64(1e9))
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to create boot partition").Err()
	}

	// Extend this partition to the end.
	rootB, err := helper.CreateNewPrimaryPartitionPercent(ctx, "ext4", 100)
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to create root partition").Err()
	}

	// Create default OSs on the newly created partitions.
	if err := btpeer.InitFAT32FS(ctx, runner, rootB, "ROOT_B"); err != nil {
		return errors.Annotate(err, "create partitions: failed initialize ROOT_B fs").Err()
	}

	if err := btpeer.InitEXT4FS(ctx, runner, bootB, "BOOT_B"); err != nil {
		return errors.Annotate(err, "create partitions: failed initialize ROOT_B fs").Err()
	}

	return nil
}

// partitionWithLabelsExistExec verifies that partitions can be found with the requested labels.
func partitionWithLabelsExistExec(ctx context.Context, info *execs.ExecInfo) error {
	argsMap := info.GetActionArgs(ctx)
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	labels := argsMap.AsStringSlice(ctx, "labels", []string{})
	for _, label := range labels {
		if _, err := btpeer.GetFSWithLabel(ctx, runner, label); err != nil {
			return errors.Annotate(err, "check fs exists: failed to find partition with label: %q", label).Err()
		}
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

// writeScript writes an executable script to the btpeer.
func writeScript(ctx context.Context, runner ssh.Runner, text string, filePath string) error {
	cmd := fmt.Sprintf("cat > %s <<\"EOF\"\n%s\nEOF", filePath, text)
	if _, err := runner.Run(ctx, 30*time.Second, "bash", "-c", cmd); err != nil {
		return errors.Annotate(err, "write script: failed to write script to file: %q", filePath).Err()
	}

	if _, err := runner.Run(ctx, 30*time.Second, "chmod", "+x", filePath); err != nil {
		return errors.Annotate(err, "write script: failed to make script executable: %q", filePath).Err()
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
	execs.Register("btpeer_has_partition_room", hasRoomToPartitionExec)
	execs.Register("btpeer_shrink_rootfs", shrinkRootFSExec)
	execs.Register("btpeer_partition_device", createPartitionsExec)
	execs.Register("btpeer_partitions_with_labels_exist", partitionWithLabelsExistExec)
	execs.Register("btpeer_device_has_standard_partitions", hasStandardPartitioningExec)
}
