// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ctr contains functions with cros-tool-runner.
package ctr

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/lab/api/passport"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/ctr"
	"go.chromium.org/infra/cros/recovery/internal/components/cft"
	"go.chromium.org/infra/cros/recovery/internal/components/pasit"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
)

// passportAddressInScope verifies that the container is known to the current scope.
func passportAddressInScopeExec(ctx context.Context, info *execs.ExecInfo) error {
	if _, err := cft.AddressFromScope(ctx, cft.PassportName(info.GetDut())); err != nil {
		return errors.Annotate(err, "cros-passport container address in scope").Err()
	}
	return nil
}

// startPassportContainerExec starts cros-passport container using ctr.
func startPassportContainerExec(ctx context.Context, info *execs.ExecInfo) error {
	ctrInfo, ok := ctr.Get(ctx)
	if !ok {
		return errors.Reason("start cros-passport: ctr is not started").Err()
	}
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("start cros-passport: dut is not provided").Err()
	}
	networkName := cft.NetworkName(dut)
	if _, err := ctrInfo.GetNetwork(ctx, networkName); err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}
	argsMap := info.GetActionArgs(ctx)
	containerTag := argsMap.AsString(ctx, "container_tag", "prod_cros-passport")
	volumes := argsMap.AsStringSlice(ctx, "container_volumes", []string{"/dev:/dev"})
	artifactDir := argsMap.AsString(ctx, "artifact_dir", "/tmp/cros-passport")
	containerImage, err := ctrInfo.GenerateContainerImagePath(ctx, cft.Passport, containerTag)
	if err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}
	containerName := cft.PassportName(dut)
	req := &api.StartTemplatedContainerRequest{
		Name:           containerName,
		ContainerImage: containerImage,
		Template: &api.Template{
			Container: &api.Template_Generic{
				Generic: &api.GenericTemplate{
					BinaryName: "cros-passport",
					BinaryArgs: []string{
						"--port",
						"0",
					},
					AdditionalVolumes: volumes,
					DockerArtifactDir: artifactDir,
				},
			},
		},
		Network: networkName,
	}
	if _, err := ctrInfo.CreateContainer(ctx, req); err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}
	log.Infof(ctx, "Container %q started!", req.Name)

	conn, err := pasit.ContainerClient(ctx, ctrInfo, dut)
	if err != nil {
		return err
	}

	if err := pasit.InitClients(ctx, conn, dut); err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}

	if err := cft.AddressToScope(ctx, ctrInfo, containerName); err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}

	return nil
}

// stopPassportContainerExec stops the runnig Passport container.
func stopPassportContainerExec(ctx context.Context, info *execs.ExecInfo) error {
	ctrInfo, ok := ctr.Get(ctx)
	if !ok {
		return errors.Reason("stop cros-passport container: ctr is not started").Err()
	}
	containerName := cft.PassportName(info.GetDut())
	if err := ctrInfo.StopContainer(ctx, containerName); err != nil {
		return errors.Annotate(err, "stop cros-passport container").Err()
	}
	log.Infof(ctx, "Container %q stopped!", containerName)
	return nil
}

// callPassportResetSwitchesExec resets all switches connected to the PassPort Host.
func callPassportResetSwitchesExec(ctx context.Context, info *execs.ExecInfo) error {
	client, err := cft.PassportSwitchClientFromScope(ctx, info.GetDut())
	if err != nil {
		return errors.Annotate(err, "reset cros-passport switches: get switch client").Err()
	}

	if _, err := client.ResetAllSwitches(ctx, &passport.ResetAllSwitchesRequest{}); err != nil {
		return errors.Annotate(err, "reset cros-passport switches: call ResetAllSwitches").Err()
	}

	return nil
}

func init() {
	execs.Register("ctr_passport_address_in_scope", passportAddressInScopeExec)
	execs.Register("ctr_passport_start", startPassportContainerExec)
	execs.Register("ctr_passport_reset_switches", callPassportResetSwitchesExec)
}
