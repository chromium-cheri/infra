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

const hostinfo1JSONV1 = `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
		"stable_versions": {
		},
		"serializer_version": 1
	}`

const hostinfo1JSONV2 = `
	{
		"labels": [
			"cros-version:lumpy-release/R66-0.0.0.0",
			"another-label"
		],
		"attributes": {
			"job_repo_url": "http://127.0.0.1"
		},
		"stable_versions": {
		},
		"serializer_version": 2
	}`

var hostinfo1Parsed *HostInfo = &HostInfo{
	Labels: []string{
		"cros-version:lumpy-release/R66-0.0.0.0",
		"another-label",
	},
	Attributes: map[string]string{
		"job_repo_url": "http://127.0.0.1",
	},
	StableVersions: map[string]string{},
}

const hostinfo2JSONV1 = `
{
	"serializer_version": 1
}
`

const hostinfo2JSONV2 = `
{
	"serializer_version": 2
}
`

var hostinfo2Parsed *HostInfo = &HostInfo{}

var hostInfoNoStableVersion = &HostInfo{
	Labels: []string{
		"cros-version:lumpy-release/R66-0.0.0.0",
	},
	Attributes: map[string]string{
		"job_repo_url": "http://127.0.0.1",
	},
}

var hostInfoToJSONToHostInfoTests = []struct {
	in   *HostInfo
	name string
}{
	{&HostInfo{}, `empty hostinfo`},
	{hostInfoNoStableVersion, `hostInfoNoStableVersion`},
}

// Test the HostInfo -> Json -> HostInfo conversion path
func TestHostInfoToJSONToHostInfo(t *testing.T) {
	t.Parallel()
	for i, tt := range hostInfoToJSONToHostInfoTests {
		t.Run(tt.name, func(t *testing.T) {
			marshalled, err := Marshal(tt.in)
			if err != nil {
				t.Fatalf("failed to marshal: %s", err)
			}
			unmarshalled, err := Unmarshal(marshalled)
			if err != nil {
				t.Errorf("failed to unmarshal: %s", err)
			}
			if !reflect.DeepEqual(unmarshalled, tt.in) {
				t.Errorf("subtest #%d wanted: (%s) got: (%s)", i, tt.in, unmarshalled)
			}
		})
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
		if !reflect.DeepEqual(got, hi) {
			t.Errorf("Write/Read roundtrip of %#v does not match, got %#v", hi, got)
			t.Errorf("Diff %s", cmp.Diff(got, hi))
		}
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
		"serializer_version": 1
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
	if err != nil {
		t.Errorf("Unmarshal should have ignored the serializer version but didn't. Parsed `%s`to %#v", blob, got)
	}
}

const emptyHostInfo = `{}`

var emptyHostInfoParsed = &HostInfo{}

const emptyHostInfoWithSerializerZero = `{"serializer_version": 0}`
const emptyHostInfoWithSerializerOne = `{"serializer_version": 1}`
const hostInfoWithNonemptyLabels = `
{
	"labels": [ "7" ]
}
`

var hostInfoWithNonemptyLabelsParsed = &HostInfo{Labels: []string{"7"}}

const hostInfoWithNonemptyAttributes = `
{
	"attributes": { "a" : "b" }
}
`

var hostInfoWithNonemptyAttributesParsed = &HostInfo{Attributes: map[string]string{"a": "b"}}

var testUnMarshalTests = []struct {
	in   string
	out  *HostInfo
	name string
}{
	{emptyHostInfo, emptyHostInfoParsed, `{}`},
	{emptyHostInfoWithSerializerZero, emptyHostInfoParsed, `serializer_version=0`},
	{emptyHostInfoWithSerializerOne, emptyHostInfoParsed, `serializer_version=1`},
	{hostInfoWithNonemptyLabels, hostInfoWithNonemptyLabelsParsed, `nonempty labels`},
	{hostInfoWithNonemptyAttributes, hostInfoWithNonemptyAttributesParsed, `nonempty attributes`},
	{hostinfo1JSONV1, hostinfo1Parsed, "nontrivial with serializer version 1"},
	{hostinfo1JSONV2, hostinfo1Parsed, "nontrivial with serializer version 2"},
	{hostinfo2JSONV1, hostinfo2Parsed, "trivial with serializer version 1"},
	{hostinfo2JSONV2, hostinfo2Parsed, "trivial with serializer version 2"},
}

func TestUnMarshal(t *testing.T) {
	for i, tt := range testUnMarshalTests {
		t.Run(tt.name, func(t *testing.T) {
			unmarshalled, err := Unmarshal([]byte(tt.in))
			if err != nil {
				t.Errorf("failed to unmarshal: %s", err)
			}
			if !reflect.DeepEqual(unmarshalled, tt.out) {
				t.Errorf(`subtest #%d
wanted: (%v)
got:    (%v)`, i, tt.out, unmarshalled)
			}
		})
	}
}
