// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"encoding/json"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
)

type versions struct {
	Rw string
	Ro string
}

type keys struct {
	Root     string
	Recovery string
}

type host struct {
	Versions *versions
	Keys     *keys
	Image    string
}

type modelFirmware struct {
	Host         *host
	Ec           *host
	Signature_ID string
}

// getAvailableFirmware returns the available firmware info inside this DUT's modelFirmware struct.
func (mf *modelFirmware) getAvailableFirmware() (string, error) {
	host := mf.Host
	if host == nil {
		return "", errors.Reason("get available firmware: no host info found in this model").Err()
	}
	versions := host.Versions
	if versions == nil {
		return "", errors.Reason("get available firmware: no versions info found in host").Err()
	}
	rw := versions.Rw
	if rw == "" {
		return "", errors.Reason("get available firmware: no rw info found in versions").Err()
	}
	return strings.TrimSpace(rw), nil
}

// readFirmwareManifest reads the firmware update manifest info and return a modelFirmware struct.
func readFirmwareManifest(ctx context.Context, args *execs.RunArgs) (*modelFirmware, error) {
	r := args.Access.Run(ctx, args.ResourceName, `chromeos-firmwareupdate --manifest`)
	if r.ExitCode != 0 {
		return nil, errors.Reason("read firmware manifest: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	firmwareUpdateResultMap := make(map[string]modelFirmware)
	if err := json.Unmarshal([]byte(r.Stdout), &firmwareUpdateResultMap); err != nil {
		return nil, errors.Annotate(err, "read firmware manifest: cannot convert command line output to map type").Err()
	}
	modelFirmware, ok := firmwareUpdateResultMap[args.DUT.Model]
	if !ok {
		return nil, errors.Reason("read firmware manifest: no %s info found in the firmware update output", args.DUT.Model).Err()
	}
	return &modelFirmware, nil
}
