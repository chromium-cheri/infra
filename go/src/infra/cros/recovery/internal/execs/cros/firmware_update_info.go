// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"go.chromium.org/luci/common/errors"
)

type Versions struct {
	Rw string
	Ro string
}

type Keys struct {
	Root     string
	Recovery string
}

type Host struct {
	Versions *Versions
	Keys     *Keys
	Image    string
}

type ModelFirmware struct {
	Host         *Host
	Ec           *Host
	Signature_ID string
}

// getAvailableFirmware returns the available firmware info inside this DUT's modelFirmware struct.
func (mf *ModelFirmware) getAvailableFirmware() (string, error) {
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
	return rw, nil
}
