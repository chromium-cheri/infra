// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dolos

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// setDolosStateExec sets the dolos state of the from the actionArgs argument.
//
// @actionArgs: the list of the string that contains the dolos state information.
// It should only contain one string in the format of: "state:x"
// x must be one of the keys from Dolos_State_value
func setDolosStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	if dolos := info.GetChromeos().GetDolos(); dolos == nil || dolos.GetHostname() == "" || dolos.GetSerialCable() == "" {
		return errors.Reason("set dolos state: dolos is not supported").Err()
	}
        resource := dolos.GetName()
	run := info.NewRunner(resource)
	output, err := run(ctx, 30*time.Second, fmt.Sprintf("/usr/bin/doloscmd get-status --serial %s", dolos.GetSerialCable()))
        log.Debugf(ctx, err)
	type DolosStatusResponse struct {
		status string
	}
        var decoded = DolosGetStatusResponse
	err := json.Unmarshal(output, &decoded)

	var mappedStatus = string
	if decoded.status == "DOLOS_OK"  {
		mappedStatus = "WORKING"
	}
	else if decoded.status == "DOLOS_UNKNOWN" {

		mappedStatus = "UNKNOWN"
	}
	else {
		mappedStatus = decoded.status
	}

	newState := strings.ToUpper(args.AsString(ctx, "state", mappedStatus))
	if newState == "" {
		return errors.Reason("set dolos state: state is not provided").Err()
	}
	log.Debugf(ctx, "Previous dolos state: %s", info.GetChromeos().GetDolos().GetState())
	if v, ok := tlw.Dolos_State_value[newState]; ok {
		info.GetChromeos().GetDolos().State = tlw.Dolos_State(v)
		log.Infof(ctx, "Set dolos state to be: %s", newState)
		return nil
	}
	return errors.Reason("set dolos state: state is %q not found", newState).Err()
}

func init() {
	execs.Register("set_dolos_state", setDolosStateExec)
}
