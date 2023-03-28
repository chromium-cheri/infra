// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/dutstate"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
	ufsProto "infra/unifiedfleet/api/v1/models"
)

// hasDutNameActionExec verifies that DUT provides name.
func hasDutNameActionExec(ctx context.Context, info *execs.ExecInfo) error {
	if info.GetDut() != nil && info.GetDut().Name != "" {
		log.Debugf(ctx, "DUT name: %q", info.GetDut().Name)
		return nil
	}
	return errors.Reason("dut name is empty").Err()
}

// regexPoolMatchExec verifies that DUT is in a pool that matches the provided regex.
func regexPoolMatchExec(ctx context.Context, info *execs.ExecInfo) error {
	actionMap := info.GetActionArgs(ctx)
	d := info.GetDut()
	if d == nil {
		return errors.Reason("regex pool match: DUT not found").Err()
	}

	inverse := actionMap.AsBool(ctx, "inverse_regex", false)
	regex := actionMap.AsString(ctx, "regex", "")
	if regex == "" {
		return errors.Reason("regex pool match: regex is empty").Err()
	}

	r, err := regexp.Compile(regex)
	if err != nil {
		return errors.Annotate(err, "regex pool match").Err()
	}

	extraAttributes := d.ExtraAttributes
	if pools, ok := extraAttributes[tlw.ExtraAttributePools]; ok {
		for _, pool := range pools {
			if r.MatchString(pool) {
				if inverse {
					return errors.Reason("regex pool match: match found when inverse requested").Err()
				}
				return nil
			}
		}
	}

	if inverse {
		return nil
	}
	return errors.Reason("regex pool match: no match found").Err()
}

// regexNameMatchExec checks if name match to provided regex.
func regexNameMatchExec(ctx context.Context, info *execs.ExecInfo) error {
	actionMap := info.GetActionArgs(ctx)
	d := info.GetDut()
	if d == nil {
		return errors.Reason("regex name match: DUT not found").Err()
	}
	regex := actionMap.AsString(ctx, "regex", "")
	if regex == "" {
		return errors.Reason("regex name match: regex is empty").Err()
	}
	m, err := regexp.MatchString(regex, d.Name)
	if err != nil {
		return errors.Annotate(err, "regex name match").Err()
	}
	if !m {
		return errors.Reason("regex name match: not match").Err()
	}
	return nil
}

// setDutStateExec sets the state of the DUT to the value passed in
// the action arguments.
func setDutStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	newState := strings.ToLower(args.AsString(ctx, "state", ""))
	if newState == "" {
		return errors.Reason("set dut state: state is not provided").Err()
	}
	state := dutstate.State(newState)
	if dutstate.ConvertToUFSState(state) == ufsProto.State_STATE_UNSPECIFIED {
		return errors.Reason("set dut state: unsupported state %q", newState).Err()
	}
	log.Debugf(ctx, "Old DUT state: %s", info.GetDut().State)
	info.GetDut().State = state
	log.Infof(ctx, "New DUT state: %s", newState)
	return nil
}

func init() {
	execs.Register("dut_has_name", hasDutNameActionExec)
	execs.Register("dut_regex_pool_match", regexPoolMatchExec)
	execs.Register("dut_regex_name_match", regexNameMatchExec)
	execs.Register("dut_set_state", setDutStateExec)
}
