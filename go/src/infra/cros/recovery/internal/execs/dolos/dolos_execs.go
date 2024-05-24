// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dolos

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// Number of seconds for program EC/BIOS to time out.
	dolosQueryTimeout = 30 * time.Minute
	// User the doloscmd to query the Dolos status.
	dolosGetStatusCmd = "/usr/bin/doloscmd get-status --serial %s"
)

// Eventually use the files generated from doloscmt.proto.
type dolosStatusResponse struct {
	Status string `json:"status"`
}

// setDolosStateExec sets the dolos state of the from the actionArgs argument.
//
// @actionArgs: the list of the string that contains the dolos state information.
// It should only contain one string in the format of: "state:x"
// x must be one of the keys from Dolos_State_value
func setDolosStateExec(ctx context.Context, info *execs.ExecInfo) error {
	args := info.GetActionArgs(ctx)
	dolos := info.GetChromeos().GetDolos()
	if dolos == nil || dolos.GetHostname() == "" || dolos.GetSerialCable() == "" {
		return errors.Reason("Dolos is not deployed on this device.").Err()
	}
	if dolos.GetSerialCable() == "" {
		return errors.Reason("Dolos serial number is empty.").Err()
	}
	resource := dolos.GetHostname()
	run := info.NewRunner(resource)
	output, _ := run(ctx, dolosQueryTimeout, fmt.Sprintf(dolosGetStatusCmd, dolos.GetSerialCable()))
	//TODO - I would like to log stderr here log.Debugf(ctx, err)

	var decoded dolosStatusResponse
	json.Unmarshal([]byte(output), &decoded)

	var mappedStatus string
	if decoded.Status == "DOLOS_OK" {
		mappedStatus = "WORKING"
	} else if decoded.Status == "DOLOS_UNKNOWN" {
		mappedStatus = "UNKNOWN"
	} else {
		mappedStatus = decoded.Status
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

