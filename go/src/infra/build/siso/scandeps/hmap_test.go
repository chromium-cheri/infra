// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"context"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

//go:generate testdata/generate_test_hmap.sh

func TestParseHeaderMap(t *testing.T) {
	ctx := context.Background()

	buf, err := os.ReadFile("testdata/test.hmap")
	if err != nil {
		t.Fatalf("failed to read testdata/test.hmap: %v", err)
	}
	got, err := ParseHeaderMap(ctx, "test.hmap", buf)
	if err != nil {
		t.Errorf("ParseHeaderMap(ctx, test.hmap, buf)=%v, %v; want nil err", got, err)
	}
	want := map[string]string{
		"Foo/Foo.h": "/private/tmp/siso-scandeps-test/ios/fooFramework/Foo.h",
		"Foo/Bar.h": "/private/tmp/siso-scandeps-test/ios/fooFramework/Bar.h",
		"Foo/Baz.h": "/private/tmp/siso-scandeps-test/ios/fooFramework/Baz.h",
		"Foo.h":     "/private/tmp/siso-scandeps-test/ios/fooFramework/Foo.h",
		"Bar.h":     "/private/tmp/siso-scandeps-test/ios/fooFramework/Bar.h",
		"Baz.h":     "/private/tmp/siso-scandeps-test/ios/fooFramework/Baz.h",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseHeaderMap -want +got:\n%s", diff)
	}
}
