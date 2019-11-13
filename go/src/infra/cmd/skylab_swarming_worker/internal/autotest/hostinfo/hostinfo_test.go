// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hostinfo

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestCanParseV1 -- nontrivial struct with serializer_version 1
func TestCanParseV1(t *testing.T) {
	hi := fromJSON(hostinfo1V1JSON)
	if hi == nil {
		t.Errorf("failed to parse v1 json")
	}
	if !reflect.DeepEqual(hi, hostinfo1Parsed) {
		t.Errorf("hostinfo1 does not parse to expected value")
	}
}

// TestCanParseV2 -- nontrivial struct with serializer_version 2
func TestCanParseV2(t *testing.T) {
	hi := fromJSON(hostinfo1V2JSON)
	if hi == nil {
		t.Errorf("failed to parse v2 json")
	}
	if !reflect.DeepEqual(hi, hostinfo1Parsed) {
		t.Errorf("hostinfo1 does not parse to expected value")
	}
}

// TestCanParseV2 -- write nontrivial struct as json with serializer_version 2
func TestCanSerializeV2(t *testing.T) {
	if !eqJSONStr(toJSON(hostinfo1Parsed), hostinfo1V2JSON) {
		t.Errorf("hostinfo1 does not serialize")
	}
}

// TestRoundTripThroughV2 -- test the struct -> v2 json -> struct path
func TestRoundTripThroughV2(t *testing.T) {
	hi := fromJSON(toJSON(hostinfo1Parsed))
	if !reflect.DeepEqual(hostinfo1Parsed, hi) {
		t.Errorf("hostinfo1 does not round trip through JSON")
	}
}

// TestEnsureDefaultFieldValues -- check that nil fields are replaced with empty structures
func TestEnsureDefaultFieldValues(t *testing.T) {
	hi := HostInfo{}
	if hi.Labels != nil {
		t.Errorf("Labels should be nil")
	}
	if hi.Attributes != nil {
		t.Errorf("Attributes should be nil")
	}
	if hi.StableVersions != nil {
		t.Errorf("StableVersions should be nil")
	}
	ensureDefaultFieldValues(&hi)
	if hi.Labels == nil {
		t.Errorf("Labels should not be nil")
	}
	if hi.Attributes == nil {
		t.Errorf("Attributes should not be nil")
	}
	if hi.StableVersions == nil {
		t.Errorf("StableVersions should not be nil")
	}
}

// TestParseEmptyHostInfoV1 -- singleton JSON map with valid version is valid
func TestParseEmptyHostInfoV1(t *testing.T) {
	hi := fromJSON(hostinfo2JSONV1)
	if !hostinfoStructurallyEqual(hi, hostinfo2Parsed) {
		t.Errorf("empty hostinfo with v1 should parse")
	}
}

// TestParseEmptyHostInfoV2 -- singleton JSON map with valid version is valid
func TestParseEmptyHostInfoV2(t *testing.T) {
	hi := fromJSON(hostinfo2JSONV2)
	if !hostinfoStructurallyEqual(hi, hostinfo2Parsed) {
		t.Errorf("empty hostinfo with v2 should parse")
	}
}

// TestParseEmptyHostInfoV2 -- singleton JSON map with invalid version is invalid
func TestHostinfoInvalidVersionShouldNotParse(t *testing.T) {
	out, err := Unmarshal([]byte(badHostinfo3))
	if err == nil {
		t.Errorf("invalid version should fail to unmarshal")
	}
	if out != nil {
		t.Errorf("invalid version should produce nil value as result")
	}
}

// TestMarshalRoundTripMissingStableVersionCompat checks that
// hostinfos without an explicit stableversion field continue
// to roundtrip
func TestMarshalRoundTripMissingStableVersionCompat(t *testing.T) {
	t.Parallel()
	var his = []*HostInfo{
		{},
		{
			Labels: []string{
				"cros-version:lumpy-release/R66-0.0.0.0",
			},
			Attributes: map[string]string{
				"job_repo_url": "http://127.0.0.1",
			},
		},
	}
	for _, hi := range his {
		d, err := Marshal(hi)
		if err != nil {
			t.Errorf("Error writing HostInfo %#v: %s", hi, err)
			continue
		}
		got, err := Unmarshal(d)
		if err != nil {
			t.Errorf("Error reading HostInfo: %#v: %s", hi, err)
		}
		if !hostinfoStructurallyEqual(got, hi) {
			t.Errorf("Write/Read roundtrip of %#v does not match, got %#v", hi, got)
			t.Errorf("Diff %s", cmp.Diff(got, hi))
		}
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	t.Parallel()
	var his = []*HostInfo{
		{},
		{
			Labels: []string{
				"cros-version:lumpy-release/R66-0.0.0.0",
			},
			Attributes: map[string]string{
				"job_repo_url": "http://127.0.0.1",
			},
			StableVersions: map[string]string{
				"cros":     "xxx-cros",
				"faft":     "xxx-faft",
				"firmware": "xxx-firmware",
			},
		},
	}
	for _, hi := range his {
		d, err := Marshal(hi)
		if err != nil {
			t.Errorf("Error writing HostInfo %#v: %s", hi, err)
			continue
		}
		got, err := Unmarshal(d)
		if err != nil {
			t.Errorf("Error reading HostInfo: %#v: %s", hi, err)
		}
		if !hostinfoStructurallyEqual(got, hi) {
			t.Errorf("Write/Read roundtrip of %#v does not match, got %#v", hi, got)
			t.Errorf("Diff %s", cmp.Diff(got, hi))
		}
	}
}

// TestWriteFormatVersion1Compat validates the marshaled HostInfo format
// version 1 does not have the StableVersions field.
func TestWriteFormatVersion1Compat(t *testing.T) {
	t.Parallel()
	// this is a version 1 hostinfo literal
	hi := HostInfo{
		Labels: []string{
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label",
		},
		Attributes: map[string]string{
			"job_repo_url": "http://127.0.0.1",
		},
	}
	got, err := Marshal(&hi)
	if err != nil {
		t.Fatalf("Error writing HostInfo %#v: %s", hi, err)
	}
	blob := `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
    	"stable_versions": {},
		"serializer_version": 2
	}`
	gotNoSpace := strings.Join(strings.Fields(string(got)), "")
	blobNoSpace := strings.Join(strings.Fields(blob), "")
	if gotNoSpace != blobNoSpace {
		t.Errorf("Incorrect format for dumped HostInfo, want: %s, got: %s.",
			blobNoSpace, gotNoSpace)
	}
}

// TestWriteFormat validates the marshaled HostInfo format, which is part of autoserv API.
func TestWriteFormat(t *testing.T) {
	t.Parallel()
	hi := HostInfo{
		Labels: []string{
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label",
		},
		Attributes: map[string]string{
			"job_repo_url": "http://127.0.0.1",
		},
		StableVersions: map[string]string{
			"cros":     "xxx-cros",
			"faft":     "xxx-faft",
			"firmware": "xxx-firmware",
		},
	}
	got, err := Marshal(&hi)
	if err != nil {
		t.Fatalf("Error writing HostInfo %#v: %s", hi, err)
	}
	blob := `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
		"stable_versions": {
			"cros": "xxx-cros",
			"faft": "xxx-faft",
			"firmware": "xxx-firmware"
		},
		"serializer_version": 2
	}`
	gotNoSpace := strings.Join(strings.Fields(string(got)), "")
	blobNoSpace := strings.Join(strings.Fields(blob), "")
	if gotNoSpace != blobNoSpace {
		t.Errorf("Incorrect format for dumped HostInfo, want: %s, got: %s.",
			blobNoSpace, gotNoSpace)
	}
}

func TestReadIncorrectSerializerVersion(t *testing.T) {
	t.Parallel()
	blob := []byte(`{"serializer_version": 0}`)
	got, err := Unmarshal(blob)
	if err == nil {
		t.Errorf("Did not return error parsing corrupted HostInfo. Parsed `%s`to %#v", blob, got)
	}
}
