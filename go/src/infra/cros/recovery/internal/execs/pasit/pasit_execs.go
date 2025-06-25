// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pasit

import (
	"context"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/lab/api/passport"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/components/cft"
	"go.chromium.org/infra/cros/recovery/internal/execs"
	"go.chromium.org/infra/cros/recovery/internal/log"
	"go.chromium.org/infra/cros/recovery/tlw"
)

// auditSwitchesExec checks that the switches described in the topology match those reported by PassPort.
func auditSwitchesExec(ctx context.Context, info *execs.ExecInfo) error {
	p := info.GetChromeos().GetPasit()
	client, err := cft.PassportSwitchClientFromScope(ctx, info.GetDut())
	if err != nil {
		return errors.Annotate(err, "audit switches: get switch client").Err()
	}

	foundSwitches := make(map[string]bool)
	resp, err := client.GetSwitches(ctx, &passport.GetSwitchesRequest{})
	if err != nil {
		// If we fail get_switch call then set to broken.
		p.State = tlw.Pasit_STATE_BROKEN
		return errors.Annotate(err, "audit switches: call GetSwitches").Err()
	}

	for _, s := range resp.Switches {
		id := strings.ToUpper(s.GetId())
		log.Debugf(ctx, "Found Switch: %q", id)
		foundSwitches[id] = true
	}

	var missingSwitches []string
	for _, d := range p.GetDevices() {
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
		p.State = tlw.Pasit_STATE_BROKEN
		return errors.Reason("audit switches: Missing switch with IDs %v", missingSwitches).Err()
	}

	return nil
}

// setPasitStateExec sets the DUT's pasit state to the requested value.
func setPasitStateExec(ctx context.Context, info *execs.ExecInfo) error {
	p := info.GetChromeos().GetPasit()
	if p == nil {
		return errors.Reason("set pasit state: pasit data is not present in dut info").Err()
	}

	actionMap := info.GetActionArgs(ctx)
	state := strings.ToUpper(actionMap.AsString(ctx, "state", ""))
	if state == "" {
		return errors.Reason("set pasit state: state is not provided").Err()
	}
	s, ok := tlw.Pasit_State_value[state]
	if !ok {
		return errors.Reason("set pasit state state: state %q is invalid", state).Err()
	}

	p.State = tlw.Pasit_State(s)
	return nil
}

func init() {
	execs.Register("pasit_audit_switches", auditSwitchesExec)
	execs.Register("pasit_set_state", setPasitStateExec)
}
