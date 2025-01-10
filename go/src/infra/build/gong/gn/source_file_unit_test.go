// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gn

import "testing"

func TestMakeSourceFile(t *testing.T) {
	// The SourceFile object should normalize the input passed to the constructor.
	// The normalizer unit test checks for all the weird edge cases for normalizing
	// so here just check that it gets called.
	for _, tc := range []struct {
		path string
		want string
	}{
		{
			path: "//foo/../bar.cc",
			want: "//bar.cc",
		},
		{
			path: "//foo/././../bar.cc",
			want: "//bar.cc",
		},
	} {
		tc := tc
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			s := makeSourceFile(tc.path)
			v := s.value.Value()
			if v != tc.want {
				t.Errorf("makeSourceFile(%q).value.Value()=%s; want=%v", tc.path, v, tc.want)
			}
		})
	}
}
