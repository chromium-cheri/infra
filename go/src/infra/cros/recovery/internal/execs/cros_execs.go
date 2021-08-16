// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs/cros"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/tlw"
)

const (
	// defaultAttemptCount tells default count of retries.
	defaultAttemptCount = 3
	// Time to wait a rebooting ChromeOS, in seconds.
	bootTimeout = 480
)

// pingCrosDUTActionExec performs ping action to the ChromeOS DUT.
func pingCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	return retry.WithTimeout(ctx, 20*time.Second, bootTimeout, func() error {
		return args.Access.Ping(ctx, args.DUT.Name, 2)
	}, "cros dut ping")
}

// sshCrosDUTActionExec performs ssh present verification for ChromeOS DUT.
func sshCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	bootId, err := cros.KernelBootId(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "cros dut ssh access").Err()
	}
	log.Debug(ctx, "Boot id: %q.", bootId)
	return retry.WithTimeout(ctx, 20*time.Second, bootTimeout, func() error {
		if r := args.Access.Run(ctx, args.DUT.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("cros dut ssh access, code: %d, %s", r.ExitCode, r.Stderr).Err()
		}
		return nil
	}, "cros dut ssh access")
}

// matchOsVersionCrosDUTActionExec matches cros version from stable-version to version on the device.
func matchOsVersionCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	expectedVersion := args.DUT.StableVersion.CrosImage
	fromDUT, err := cros.ReleaseBuildPath(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "match os version").Err()
	}
	if fromDUT != expectedVersion {
		return errors.Reason("match os version: mismatch, expected %q, found %q", expectedVersion, fromDUT).Err()
	}
	return nil
}

// rebootCrosDUTActionExec reboots the cros DUT.
func rebootCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	bootId, err := cros.KernelBootId(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "cros reboot").Err()
	}
	log.Debug(ctx, "Boot id: %q.", bootId)
	if r := args.Access.Run(ctx, args.DUT.Name, cros.RebootCommand); r.ExitCode != 0 {
		return errors.Reason("cros reboot: failed. Exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	return nil
}

// hasKernelUpdateCrosDUTActionExec fails is kernel does not have any update.
func hasKernelUpdateCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	yes, err := cros.IsKernelPriorityChanged(ctx, args.DUT.Name, args.Access)
	if err != nil {
		// If Kernel priority fail, then we only print it and report as kernel does not have any update.
		log.Debug(ctx, "Kernel has update: failed to check priority %s.", err)
		return nil
	}
	if !yes {
		return errors.Reason("kernel has update: does not have update").Err()
	}
	return nil
}

func hasNoRunningProvisioningCrosDUTActionExec(ctx context.Context, args *RunArgs) error {
	if !cros.IsProvisioningInRunning(ctx, args.DUT.Name, args.Access) {
		return errors.Reason("has running provisioning: it is running now").Err()
	}
	return nil
}

func clearTPMOwnerRequestCrosActionExec(ctx context.Context, args *RunArgs) error {
	cmd := "crossystem clear_tpm_owner_request=1"
	if r := args.Access.Run(ctx, args.DUT.Name, cmd); r.ExitCode != 0 {
		return errors.Reason("reset TPM: failed. Exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	return nil
}

func stopPowerdCrosActionExec(ctx context.Context, args *RunArgs) error {
	cmd := "stop powerd"
	if r := args.Access.Run(ctx, args.DUT.Name, cmd); r.ExitCode != 0 {
		return errors.Reason("stop powerd: failed. Exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	return nil
}

func provisionReadOsVersionCrosActionExec(ctx context.Context, args *RunArgs) error {
	version, err := cros.ReleaseBuildPath(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "read os version").Err()
	}
	log.Debug(ctx, "ChromeOS version on the dut: %s.", version)
	if args.DUT.ProvisionInfo == nil {
		args.DUT.ProvisionInfo = &tlw.DUTProvisionInfo{}
	}
	args.DUT.ProvisionInfo.CrosVersion = version
	return nil
}

func provisionUpdateJobRepoUTLCrosActionExec(ctx context.Context, args *RunArgs) error {
	version, err := cros.ReleaseBuildPath(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "update job repo url").Err()
	}
	log.Debug(ctx, "ChromeOS version on the dut: %s.", version)
	jobRepoURL, err := args.Access.GetImageUrl(ctx, args.DUT.Name, version)
	if err != nil {
		return errors.Annotate(err, "update job repo url").Err()
	}
	log.Debug(ctx, "New job repo URL: %s.", jobRepoURL)
	if args.DUT.ProvisionInfo == nil {
		args.DUT.ProvisionInfo = &tlw.DUTProvisionInfo{}
	}
	args.DUT.ProvisionInfo.JobRepoURL = jobRepoURL
	return nil
}

func init() {
	execMap["cros_ping"] = pingCrosDUTActionExec
	execMap["cros_ssh"] = sshCrosDUTActionExec
	execMap["cros_os_version_match"] = matchOsVersionCrosDUTActionExec
	execMap["cros_provision_read_os_version"] = provisionReadOsVersionCrosActionExec
	execMap["cros_provision_update_job_repo_url"] = provisionUpdateJobRepoUTLCrosActionExec
	execMap["cros_reboot"] = rebootCrosDUTActionExec
	execMap["cros_has_kernel_update"] = hasKernelUpdateCrosDUTActionExec
	execMap["cros_has_no_running_provision"] = hasNoRunningProvisioningCrosDUTActionExec
	execMap["cros_clear_tpm_owner_request"] = clearTPMOwnerRequestCrosActionExec
	execMap["cros_stop_powerd"] = stopPowerdCrosActionExec
}
