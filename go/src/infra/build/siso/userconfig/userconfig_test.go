// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package userconfig

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUnmarshal(t *testing.T) {
	for _, tc := range []struct {
		name string
		buf  []byte
		want userConfig
	}{
		{
			name: "empty",
			want: map[string]map[string]string{},
		},
		{
			name: "basic",
			buf: []byte(`
# comment
[auth]
credential_helper = /path/to/helper
[core]
project = cloud-project-id

[reapi]
instance = default_instance
[o11y]
verbose_failures = false
enable_resultstore = true
`),
			want: map[string]map[string]string{
				"auth": {
					"credential_helper": "/path/to/helper",
				},
				"core": {
					"project": "cloud-project-id",
				},
				"reapi": {
					"instance": "default_instance",
				},
				"o11y": {
					"verbose_failures":   "false",
					"enable_resultstore": "true",
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got userConfig
			err := unmarshal(tc.buf, &got)
			if err != nil {
				t.Fatalf("unmarshal(%q, got)=%v; want nil err", tc.buf, err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("unmarshal(%q, got); diff -want +got:\n%s", tc.buf, diff)
			}
		})
	}
}

func TestUnmarshal_error(t *testing.T) {
	for _, tc := range []struct {
		name string
		buf  []byte
	}{
		{
			name: "unknownCategory",
			buf: []byte(`
[hashfs]
state_fs_file = .siso_fs_state
`),
		},
		{
			name: "noCategory",
			buf: []byte(`
project = cloud-project-id
`),
		},
		{
			name: "invalid-line",
			buf: []byte(`
[core]
project: cloud-project-id
`),
		},
		{
			name: "duplicateCategory",
			buf: []byte(`
[reapi]
instance = default_instance
[reapi]
address = host:port
`),
		},
		{
			name: "unknownKey",
			buf: []byte(`
[core]
username = foo
`),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got userConfig
			err := unmarshal(tc.buf, &got)
			if err == nil {
				t.Errorf("unmarshal(%q, got)=%v; want error", tc.buf, err)
			}
		})
	}
}
