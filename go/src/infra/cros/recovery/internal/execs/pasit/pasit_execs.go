// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pasit

import (
	"context"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/lab/api/passport"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/recovery/dev"
	"go.chromium.org/infra/cros/recovery/internal/components/cft"
	"go.chromium.org/infra/cros/recovery/internal/components/pasit"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/localtlw/localproxy"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/tlw"
)

// connectToExistingContainerExec connects to a PASIT container already running rather than using ctr.
//
// This is used when:
//  1. Testing locally (we forward the port to our dev machine)
//  2. Container is already running on a lab machine (i.e. not satlab where we start the)
//     container each time.
func connectToExistingContainerExec(ctx context.Context, info *execs.ExecInfo) error {
	// If dev mode, then try to just connect directly to the port
	address := info.GetChromeos().GetPasit().GetHostname()
	if dev.IsActive(ctx) {
		// If dev, allow for using local proxy to swap out resources.
		address = localproxy.BuildAddr(address)
	}

	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("connect to existing container: dut is not provided").Err()
	}

	conn, err := common.ConnectWithService(ctx, address)
	if err != nil {
		return errors.Annotate(err, "connect to existing container: get client %q", address).Err()
	}

	if err := pasit.InitClients(ctx, conn, dut); err != nil {
		return errors.Annotate(err, "connect to existing container: start cros-passport container").Err()
	}

	if err := cft.ServiceAddressToScope(ctx, cft.PassportName(dut), address); err != nil {
		return errors.Annotate(err, "connect to existing container: cft address to scopes").Err()
	}

	return nil
}

// auditSwitchesExec checks that the switches described in the topology match those reported by PassPort.
func auditSwitchesExec(ctx context.Context, info *execs.ExecInfo) error {
	client, err := cft.PassportSwitchClientFromScope(ctx, info.GetDut())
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
		delete(foundSwitches, id)
	}

	for id := range foundSwitches {
		log.Debugf(ctx, "Found extra switch: %q", id)
	}

	if len(missingSwitches) > 0 {
		return errors.Reason("audit switches: Missing switch with IDs %v", missingSwitches).Err()
	}

	return nil
}

func init() {
	execs.Register("pasit_connect_to_existing_container", connectToExistingContainerExec)
	execs.Register("pasit_audit_switches", auditSwitchesExec)
}
