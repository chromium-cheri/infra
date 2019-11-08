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
	version := vhi.SerializerVersion
	switch version {
	case 1:
	case 2:
		return vhi.HostInfo, nil
	}
	return nil, fmt.Errorf("Can not unmarshal HostInfo with serializer version %d", version)
}

// Marshal serializes the HostInfo struct into a slice of bytes.
func Marshal(hi *HostInfo) ([]byte, error) {
	vhi := versionedHostInfo{
		HostInfo:          hi,
		SerializerVersion: currentSerializerVersion,
	}
	return json.Marshal(vhi)
}
