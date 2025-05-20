// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pasit

import (
	"context"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/lab/api/passport"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/recovery/ctr"
	"go.chromium.org/infra/cros/recovery/dev"
	"go.chromium.org/infra/cros/recovery/internal/components/cft"
	"go.chromium.org/infra/cros/recovery/internal/components/pasit"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/localtlw/localproxy"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/tlw"
)

// containerAddressInScope verifies that the container is known to the current scope.
func containerAddressInScope(ctx context.Context, info *execs.ExecInfo) error {
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("container address in scope: dut is not provided").Err()
	}

	if _, err := cft.AddressFromScope(ctx, cft.PassportName(dut)); err != nil {
		return errors.Annotate(err, "container address in scope").Err()
	}
	return nil
}

// connectToExistingContainerExec connects to a container already running.
//
// This is used when:
//  1. Testing locally (we forward the port to our dev machine)
//  2. Container is already running on a lab machine (i.e. not satlab where we start the)
//     container each time.
func connectToExistingContainerExec(ctx context.Context, info *execs.ExecInfo) error {
	// If dev mode, then try to just connect directly to the port
	address := ""
	if dev.IsActive(ctx) {
		// If dev, allow for using local proxy to swap out resources.
		address = localproxy.BuildAddr(info.GetActiveResource())
	} else {
		// Not dev -> use whatever is in the pasport hostname.
		address = info.GetChromeos().GetPasit().GetHostname()
	}

	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("connect to existing container: dut is not provided").Err()
	}

	conn, err := common.ConnectWithService(ctx, address)
	if err != nil {
		return errors.Annotate(err, "get client %q", address).Err()
	}

	if err := pasit.InitClients(ctx, conn, dut); err != nil {
		return errors.Annotate(err, "start cros-passport container").Err()
	}

	if err := cft.ServiceAddressToScope(ctx, cft.PassportName(dut), address); err != nil {
		return errors.Annotate(err, "cft address to scopes").Err()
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

// resetSwitches resets all switches connected to the PassPort Host.
func resetSwitches(ctx context.Context, info *execs.ExecInfo) error {
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("reset switches: dut is not provided").Err()
	}

	client, err := pasit.SwitchClient(ctx, dut)
	if err != nil {
		return errors.Annotate(err, "reset switches: get switch client").Err()
	}

	if _, err := client.ResetAllSwitches(ctx, &passport.ResetAllSwitchesRequest{}); err != nil {
		return errors.Annotate(err, "reset switches: call ResetAllSwitches").Err()
	}

	return nil
}

// auditSwitches checks that the switches described in the topology match those reported by PassPort.
func auditSwitches(ctx context.Context, info *execs.ExecInfo) error {
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("audit switches: dut is not provided").Err()
	}

	client, err := pasit.SwitchClient(ctx, dut)
	if err != nil {
		return errors.Annotate(err, "audit switches: get switch client").Err()
	}

	foundSwitches := make(map[string]bool)
	resp, err := client.GetSwitches(ctx, &passport.GetSwitchesRequest{})
	if err != nil {
		return errors.Annotate(err, "audit switches: call GetSwitches").Err()
	}

	for _, s := range resp.Switches {
		id := strings.ToUpper(s.GetId())
		log.Debugf(ctx, "Found Switch: %q", id)
		foundSwitches[id] = true
	}

	var missingSwitches []string
	for _, d := range info.GetChromeos().GetPasit().GetDevices() {
		if d.GetType() != tlw.Pasit_Device_SWITCH_FIXTURE {
			continue
		}
		id := strings.ToUpper(d.GetId())
		if !foundSwitches[id] {
			log.Debugf(ctx, "Missing Switch: %q", id)
			missingSwitches = append(missingSwitches, id)
		}
	}

	if len(missingSwitches) > 0 {
		return errors.Reason("audit switches: Missing switch with IDs %v", missingSwitches).Err()
	}

	return nil
}

func init() {
	execs.Register("pasit_container_address_in_scope", containerAddressInScope)
	execs.Register("pasit_connect_to_existing_container", connectToExistingContainerExec)
	execs.Register("pasit_start_passport", startPassportContainerExec)
	execs.Register("pasit_audit_switches", auditSwitches)
	execs.Register("pasit_reset_switches", auditSwitches)
}
