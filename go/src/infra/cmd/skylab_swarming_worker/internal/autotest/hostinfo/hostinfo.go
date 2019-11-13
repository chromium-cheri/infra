// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package hostinfo provides support for Autotest's serialized
// hostinfo data.
package hostinfo

import (
	"encoding/json"
	"fmt"
)

// HostInfo stores the host information.  Hostinfo files are used to
// pass host information to Autotest and receive host information
// changes from Autotest.
type HostInfo struct {
	Labels         []string          `json:"labels"`
	Attributes     map[string]string `json:"attributes"`
	StableVersions map[string]string `json:"stable_versions"`
}

type versionedHostInfo struct {
	*HostInfo
	SerializerVersion int `json:"serializer_version"`
}

// current serializer version:                 2
// current supported serializer versions:  {1, 2}
const currentSerializerVersion = 2

// Unmarshal deserializes a HostInfo struct from a slice of bytes.
func Unmarshal(blob []byte) (*HostInfo, error) {
	var vhi versionedHostInfo
	if err := json.Unmarshal(blob, &vhi); err != nil {
		return nil, err
	}
	switch version := vhi.SerializerVersion; version {
	case 1, 2:
		if vhi.HostInfo == nil {
			vhi.HostInfo = &HostInfo{}
		}
		ensureDefaultFieldValues(vhi.HostInfo)
		return vhi.HostInfo, nil
	default:
		return nil, fmt.Errorf("Can not unmarshal HostInfo with serializer version %d", version)
	}
}

// Marshal serializes the HostInfo struct into a slice of bytes.
func Marshal(hi *HostInfo) ([]byte, error) {
	ensureDefaultFieldValues(hi)
	vhi := versionedHostInfo{
		HostInfo:          hi,
		SerializerVersion: currentSerializerVersion,
	}
	return json.Marshal(vhi)
}

// ensureDefaultFieldValues -- ensure that maps and slices in HostInfo are non-nil
func ensureDefaultFieldValues(hi *HostInfo) {
	if hi.Labels == nil {
		hi.Labels = []string{}
	}
	if hi.Attributes == nil {
		hi.Attributes = make(map[string]string)
	}
	if hi.StableVersions == nil {
		hi.StableVersions = make(map[string]string)
	}
}
