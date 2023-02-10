// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package makeutil

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseDeps(t *testing.T) {
	for _, tc := range []struct {
		name     string
		depsfile []byte
		want     []string
	}{
		{
			name:     "simple",
			depsfile: []byte("foo.o:\tbar baz qux"),
			want: []string{
				"bar",
				"baz",
				"qux",
			},
		},
		{
			name:     "whitespace",
			depsfile: []byte("foo.o: bar\n  baz\tqux\r\n  quux"),
			want: []string{
				"bar",
				"baz",
				"qux",
				"quux",
			},
		},
		{
			name:     "escapenewline",
			depsfile: []byte("foo.o:\tbar\\\n\tbaz\\\r\nqux"),
			want: []string{
				"bar",
				"baz",
				"qux",
			},
		},
		{
			name:     "escapebackslash",
			depsfile: []byte(`foo.o: bar\\baz`),
			want: []string{
				`bar\\baz`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseDeps(tc.depsfile)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ParseDeps(%q) -want +got:\n%s", tc.depsfile, diff)
			}
		})
	}
}
