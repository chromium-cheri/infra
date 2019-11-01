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

// TODO(gregorynisbet): the 1 -> 2 change is backwards compatible.
// should the serializer version be 1 or 2 ?
const supportedSerializerVersion = 2

// Unmarshal deserializes a HostInfo struct from a slice of bytes.
func Unmarshal(blob []byte) (*HostInfo, error) {
	var vhi versionedHostInfo
	if err := json.Unmarshal(blob, &vhi); err != nil {
		return nil, err
	}
	if vhi.SerializerVersion != supportedSerializerVersion {
		return nil, fmt.Errorf("Can not unmarshal HostInfo with serializer version %d",
			vhi.SerializerVersion)
	}
	return vhi.HostInfo, nil
}

// Marshal serializes the HostInfo struct into a slice of bytes.
func Marshal(hi *HostInfo) ([]byte, error) {
	vhi := versionedHostInfo{
		HostInfo:          hi,
		SerializerVersion: supportedSerializerVersion,
	}
	return json.Marshal(vhi)
}
