// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ctr contains functions with cros-tool-runner.
package ctr

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/ctr"
	"infra/cros/recovery/internal/components/cft"
	"infra/cros/recovery/internal/components/cft/adb"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

func startServoNexusExec(ctx context.Context, info *execs.ExecInfo) error {
	ctrInfo, ok := ctr.Get(ctx)
	if !ok {
		return errors.Reason("start servo-nexus: ctr is not started").Err()
	}
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("start servo-nexus: dut is not provided").Err()
	}
	networkName := cft.NetworkName(dut)
	if _, err := ctrInfo.GetNetwork(ctx, networkName); err != nil {
		return errors.Annotate(err, "start servo-nexus").Err()
	}
	argsMap := info.GetActionArgs(ctx)
	containerRepo := argsMap.AsString(ctx, "container_repo", "us-docker.pkg.dev/cros-registry/test-services/servo-nexus")
	containerTag := argsMap.AsString(ctx, "container_tag", "prod") //oct_18_b
	volumes := argsMap.AsStringSlice(ctx, "container_volumes", []string{"/creds:/creds"})
	artifactDir := argsMap.AsString(ctx, "artifact_dir", "/tmp/servod")
	containerImage := containerRepo + ":" + containerTag
	containerName := cft.ServoNexusName(dut)
	req := &api.StartTemplatedContainerRequest{
		Name:           containerName,
		ContainerImage: containerImage,
		Template: &api.Template{
			Container: &api.Template_Generic{
				Generic: &api.GenericTemplate{
					BinaryName: "cros-servod",
					BinaryArgs: []string{
						"server",
						"-server_port",
						"0",
					},
					AdditionalVolumes: volumes,
					DockerArtifactDir: artifactDir,
				},
			},
		},
		Network: networkName,
		// ArtifactDir: c.artifactsDir, defined below in the call.
	}
	if _, err := ctrInfo.CreateContainer(ctx, req); err != nil {
		return errors.Annotate(err, "start servo-nexus").Err()
	}
	log.Infof(ctx, "Container %q started!", req.Name)
	adbClient, err := adb.ServiceClient(ctx, ctrInfo, dut)
	if err != nil {
		return errors.Annotate(err, "start servo-nexus").Err()
	}
	err = adb.ToScope(ctx, dut, adbClient)
	return errors.Annotate(err, "start servo-nexus").Err()
}

func stopServoNexusExec(ctx context.Context, info *execs.ExecInfo) error {
	ctrInfo, ok := ctr.Get(ctx)
	if !ok {
		return errors.Reason("stop servo-nexus: ctr is not started").Err()
	}
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("stop servo-nexus: dut is not provided").Err()
	}
	containerName := cft.ServoNexusName(dut)
	if err := ctrInfo.StopContainer(ctx, containerName); err != nil {
		return errors.Annotate(err, "stop servo-nexus").Err()
	}
	log.Infof(ctx, "Container %q stopped!", containerName)
	return nil
}

func init() {
	execs.Register("ctr_start_servo_nexus", startServoNexusExec)
	execs.Register("ctr_stop_servo_nexus", stopServoNexusExec)
}
