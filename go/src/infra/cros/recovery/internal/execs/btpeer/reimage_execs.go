// Copyright 2023 The Chromium Authors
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
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/wifirouter/ssh"
	"infra/cros/recovery/internal/log"
)

const imgFile = "/tmp/rpi.img"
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

copy_exec /sbin/findfs /sbin
copy_exec /sbin/e2fsck /sbin
copy_exec /sbin/resize2fs /sbin
copy_exec /sbin/parted /sbin
copy_exec /bin/lsblk /bin
copy_exec /bin/partx /bin
`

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

# Need to wait for device to be enumerated
COUNT=0
PARTITION=$(findfs "$ROOT")
while [-z "$DEVICE"] && [$COUNT -lt 15]; do 
	DEVICE=$(lsblk -no pkname "$PARTITION")
	((COUNT++))
	sleep 1
done

PART_NUMBER=$(partx -rgo NR "$PARTITION")

e2fsck -y -v -f "$PARTITION"
resize2fs -f "$PARTITION" 8G
echo Yes | parted "/dev/$DEVICE" ---pretend-input-tty resizepart $PART_NUMBER 9G

echo DONE
sleep 30
`

// initrdIsEnabledExec verifies that initrd is being used on the device.
func initrdIsEnabledExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.GetDut() == nil {
		return errors.Reason("dut is nil").Err()
	}

	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	// Check that we find initrd messages in the dmesg.
	if _, err := runner.Run(ctx, time.Minute, "sudo", "bash", "-c", "dmesg -T | grep \"initrd\""); err != nil {
		return errors.Annotate(err, "enable initrd: failed to enable initrd building on Raspberry Pi").Err()
	}
	return nil
}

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

	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, 5*time.Minute); err != nil {
		return errors.Annotate(err, "failed to reboot btpeer").Err()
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

	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, 5*time.Minute); err != nil {
		return errors.Annotate(err, "failed to reboot btpeer").Err()
	}

	return nil
}

// shrinkRootFSExec creates a pre-mount hook to switch the rootfs.
func shrinkRootFSExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.GetDut() == nil {
		return errors.Reason("dut is nil").Err()
	}

	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// Create a hook to copy CLI utilities into initrd image during build so it can be used by premount hok.
	if err := writeScript(ctx, runner, copyInitrdUtils, "/etc/initramfs-tools/hooks/shrinkutils"); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to create copy utility hook").Err()
	}

	// Create a hook to resize the partition before the rootfs is loaded.
	if err := writeScript(ctx, runner, shrinkRootFSCmd, "/etc/initramfs-tools/scripts/init-premount/resizepart"); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to create shrink hook").Err()
	}

	if err := buildInitrd(ctx, runner); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to build initial initrd image").Err()
	}

	// Reboot device so sh
	if err := ssh.Reboot(ctx, runner, 10*time.Second, 10*time.Second, 8*time.Minute); err != nil {
		return errors.Annotate(err, "shrink rootfs: failed to reboot device").Err()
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

// hasStandardPartitioningExec checks that the device has the normal os partition scheme (1 boot and 1 rootfs partition.)
func hasStandardPartitioningExec(ctx context.Context, info *execs.ExecInfo) error {
	return nil
}

// updatePartitionIDExec modifies the partition IDs in the newly flashed partitions to match those of the physical disk.
//
// Without this, the raspberry PI will search for partitions that match the UUID in the image since it's expecting
// that we dd the entire .img to the device rather than individual partitions.
func updatePartitionIDExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// First find the partitions that need to be updated.
	rootB, err := btpeer.GetFSWithLabel(ctx, runner, "ROOT_B")
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to find ROOT_B partition").Err()
	}

	bootB, err := btpeer.GetFSWithLabel(ctx, runner, "BOOT_B")
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to find BOOT_B partition").Err()
	}

	// Mount image that was flashed.
	device, err := btpeer.LoopImage(ctx, runner, imgFile)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to get and associate image").Err()
	}

	imgBootDev := fmt.Sprintf("%sp1", device)
	imgRootDev := fmt.Sprintf("%sp2", device)

	// Replace the partition ID in the image with the ones on the actual device.
	imgBootMount, err := btpeer.MountDevice(ctx, runner, bootB)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to mount image boot partition").Err()
	}

	imgRootMount, err := btpeer.MountDevice(ctx, runner, rootB)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to mount image boot partition").Err()
	}

	// Get the devices that we are going to flash.
	bootBPartID, err := btpeer.GetPartitionID(ctx, runner, bootB)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to get BOOT_B partition ID").Err()
	}

	rootBPartID, err := btpeer.GetPartitionID(ctx, runner, rootB)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to get ROOT_B partition ID").Err()
	}

	imgBootPartID, err := btpeer.GetPartitionID(ctx, runner, imgBootDev)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to get image boot partition ID").Err()
	}

	imgRootPartID, err := btpeer.GetPartitionID(ctx, runner, imgRootDev)
	if err != nil {
		return errors.Annotate(err, "update partition id: failed to get image root partition ID").Err()
	}

	if err := btpeer.ReplaceText(ctx, runner, imgRootPartID, rootBPartID, imgRootMount+"/etc/fstab"); err != nil {
		return errors.Annotate(err, "update partition id: failed to replace old image root PART ID").Err()
	}

	if err := btpeer.ReplaceText(ctx, runner, imgBootPartID, bootBPartID, imgRootMount+"/etc/fstab"); err != nil {
		return errors.Annotate(err, "update partition id: failed to replace old image root PART ID").Err()
	}

	if err := btpeer.ReplaceText(ctx, runner, imgRootPartID, rootBPartID, imgBootMount+"/cmdline.txt"); err != nil {
		return errors.Annotate(err, "update partition id: failed to replace old image root PART ID").Err()
	}
	return nil
}

// provisionExec partitions the device.
func provisionExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())

	// First find the partitions we are going to flash.
	rootB, err := btpeer.GetFSWithLabel(ctx, runner, "ROOT_B")
	if err != nil {
		return errors.Annotate(err, "provision: failed to find ROOT_B partition").Err()
	}
	bootB, err := btpeer.GetFSWithLabel(ctx, runner, "BOOT_B")
	if err != nil {
		return errors.Annotate(err, "provision: failed to find BOOT_B partition").Err()
	}

	img := "https://downloads.raspberrypi.com/raspios_lite_arm64/images/raspios_lite_arm64-2023-12-11/2023-12-11-raspios-bookworm-arm64-lite.img.xz"
	runner.Run(ctx, 3*time.Minute, "wget", img, "-O", imgFile+".xz")
	runner.Run(ctx, 5*time.Minute, "unxz", imgFile+".xz")

	device, err := btpeer.LoopImage(ctx, runner, imgFile)
	if err != nil {
		return errors.Annotate(err, "provision: failed to get and associate image").Err()
	}

	imgBootDev := fmt.Sprintf("%sp1", device)
	imgRootDev := fmt.Sprintf("%sp2", device)

	// Change partition IDs on device before flashing.
	// Do this here so if something goes wrong during the flashing the partition
	// The ID will still exist so we can find the correct partition next time.
	if err := btpeer.SetEXTLabel(ctx, runner, imgRootDev, "ROOT_B"); err != nil {
		return errors.Annotate(err, "provision: failed to label ROOT_B").Err()
	}

	if err := btpeer.SetFAT32Label(ctx, runner, imgBootDev, "BOOT_B"); err != nil {
		return errors.Annotate(err, "provision: failed to label BOOT_B").Err()
	}

	// Flash boot partition.
	if err := btpeer.FlashImage(ctx, runner, imgBootDev, bootB); err != nil {
		return errors.Annotate(err, "provision: failed to flash BOOT_B parition").Err()
	}

	// Flash root partition.
	if err := btpeer.FlashImage(ctx, runner, imgRootDev, rootB); err != nil {
		return errors.Annotate(err, "provision: failed to flash ROOT_B parition").Err()
	}

	return updatePartitionIDExec(ctx, info)
}

// createPartitionsExec partitions the boot device for AB partitioning.
func createPartitionsExec(ctx context.Context, info *execs.ExecInfo) error {
	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	helper, err := btpeer.NewPatitionHelperForPath(ctx, runner, "/")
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

	if err := btpeer.SetFAT32Label(ctx, runner, rootA, "ROOT_A"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	if err := btpeer.SetEXTLabel(ctx, runner, bootA, "BOOT_A"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	// Create new partitions and add labels.
	bootB, err := helper.CreateNewPrimaryPartition(ctx, "fat32", int64(1e9))
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to create boot partition").Err()
	}

	rootB, err := helper.CreateNewPrimaryPartition(ctx, "ext4", int64(8e9))
	if err != nil {
		return errors.Annotate(err, "create partitions: failed to create root partition").Err()
	}

	if err := btpeer.InitEXT4FS(ctx, runner, rootB); err != nil {
		return errors.Annotate(err, "create partitions: failed initialize ROOT_B fs").Err()
	}

	if err := btpeer.SetFAT32Label(ctx, runner, bootB, "BOOT_B"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	if err := btpeer.SetEXTLabel(ctx, runner, rootB, "ROOT_B"); err != nil {
		return errors.Annotate(err, "create partitions: failed to label ROOT_A").Err()
	}

	return nil
}

// setTempBootPartitionExec temporarily boots into the specified partition.
func setTempBootPartitionExec(ctx context.Context, info *execs.ExecInfo) error {
	argsMap := info.GetActionArgs(ctx)
	partition := argsMap.AsString(ctx, "partition", "")
	if partition == "" {
		return errors.Reason("No partition label provided.").Err()
	}

	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	bootPart, err := btpeer.GetFSWithLabel(ctx, runner, partition)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to find BOOT_A partition").Err()
	}

	bootPartNumber, err := btpeer.GetPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set temp boot partition: failed to get BOOT_A partition number").Err()
	}

	// Reboot command on raspberry pi allows an argument to specify which partition to "try" to boot from on
	// the next boot.
	cmd := fmt.Sprintf("reboot %s", bootPartNumber)
	if err := runner.RunInBackground(ctx, time.Minute, "sudo", cmd); err != nil {
		return errors.Annotate(err, "set tmp boot partition: failed to reboot from partition %s", bootPartNumber).Err()
	}

	return cros.WaitUntilSSHable(ctx, 5*time.Minute, 10*time.Second, runner.Run, log.Get(ctx))
}

// setPermBootPartitionExec permanently boots into the requested partition.
func setPermBootPartitionExec(ctx context.Context, info *execs.ExecInfo) error {
	argsMap := info.GetActionArgs(ctx)
	partition := argsMap.AsString(ctx, "partition", "")
	if partition == "" {
		return errors.Reason("No partition label provided.").Err()
	}

	runner := btpeer.NewSshRunner(info.GetAccess(), info.GetActiveResource())
	bootPart, err := btpeer.GetFSWithLabel(ctx, runner, partition)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find BOOT_A partition").Err()
	}

	bootPartNumber, err := btpeer.GetPartitionNumber(ctx, runner, bootPart)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get BOOT_A partition number").Err()
	}

	// Raspberry PI kernel will search the first partition (BOOT_A) for the autoboot.txt file,
	// so mount that one (if it's not already).
	bootA, err := btpeer.GetFSWithLabel(ctx, runner, "BOOT_A")
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to find BOOT_B partition").Err()
	}

	imgBootMount, err := btpeer.MountDevice(ctx, runner, bootA)
	if err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to mount image boot partition").Err()
	}

	// Ensure that the partition that we're setting as the perm partition is the one we're
	// currently booted into so there's no risk of booting into the wrong partition.
	if dev, err := btpeer.GetMountDeviceForPath(ctx, runner, "/boot/"); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to get current boot device.").Err()
	} else if dev != bootPart {
		return errors.Reason("set perm boot partition: cannot set %q as default boot device since we're not currently booted into it.", bootPart).Err()
	}

	tryBootText := fmt.Sprintf("[all]\ntryboot_a_b=1\nboot_partition=%s", bootPartNumber)
	filePath := imgBootMount + "/autoboot.txt"
	cmd := fmt.Sprintf("cat > %s <<\"EOF\"\n%s\nEOF", filePath, tryBootText)
	if _, err := runner.Run(ctx, time.Minute, "sudo", "bash", "-c", cmd); err != nil {
		return errors.Annotate(err, "set perm boot partition: failed to write autoboot.txt file").Err()
	}

	return nil
}

// buildInitrd builds a new /boot/initrd.img image.
func buildInitrd(ctx context.Context, runner ssh.Runner) error {
	cmd := "update-initramfs -c -k $(uname -r)"
	if _, err := runner.Run(ctx, time.Minute, "sudo", cmd); err != nil {
		return errors.Annotate(err, "build initrd: failed to re-create initrd.img").Err()
	}
	cmd = `cp "/boot/initrd.img-$(uname -r)" /boot/initrd.img`
	if _, err := runner.Run(ctx, time.Minute, "sudo", cmd); err != nil {
		return errors.Annotate(err, "build initrd: failed to copy initrd.img").Err()
	}
	return nil
}

// writeScript writes an executable script to the btpeer.
func writeScript(ctx context.Context, runner ssh.Runner, text string, filePath string) error {
	cmd := fmt.Sprintf("cat > %s <<\"EOF\"\n%s\nEOF", filePath, text)
	if _, err := runner.Run(ctx, time.Minute, "sudo", "bash", "-c", cmd); err != nil {
		return errors.Annotate(err, "write script: failed to write script to file: %q", filePath).Err()
	}

	if _, err := runner.Run(ctx, time.Minute, "sudo", "chmod", "+x", filePath); err != nil {
		return errors.Annotate(err, "write script: failed to make script executable: %q", filePath).Err()
	}

	return nil
}

func addOptionToConfig(ctx context.Context, runner ssh.Runner, filePath string, option string) error {
	// Check if line with option exists.
	existsCmd := fmt.Sprintf("cat %q | grep -Fx %q", filePath, option)
	if out, err := runner.Run(ctx, time.Minute, "sudo", existsCmd); err == nil && strings.TrimSpace(out) != "" {
		// Option already exists.
		return nil
	}

	// Enable building initrd images in the kernel.
	optionCmd := fmt.Sprintf("'echo %q >> %q'", option, filePath)
	if _, err := runner.Run(ctx, time.Minute, "sudo", "bash", "-c", optionCmd); err != nil {
		return errors.Annotate(err, "add config option: failed to write %q to file %q", option, filePath).Err()
	}
	return nil
}

func removeOptionFromConfig(ctx context.Context, runner ssh.Runner, filePath string, option string) error {
	// Check if line with option exists.
	existsCmd := fmt.Sprintf("cat %q | grep -Fx %q", filePath, option)
	if out, err := runner.Run(ctx, time.Minute, "sudo", existsCmd); err != nil || strings.TrimSpace(out) == "" {
		// Option not found
		return nil
	}

	optionCmd := fmt.Sprintf("sed -i '^%s$' %s", option, filePath)
	if _, err := runner.Run(ctx, time.Minute, "sudo", optionCmd); err != nil {
		return errors.Annotate(err, "remove config option: failed to remove line %q to file %q", option, filePath).Err()
	}
	return nil
}
