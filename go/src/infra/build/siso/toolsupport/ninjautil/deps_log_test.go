// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// TODO(b/267409605): At minimum have test parity with
// https://github.com/ninja-build/ninja/blob/master/src/deps_log_test.cc

func TestReadWriteDepsLog(t *testing.T) {
	ctx := context.Background()
	fname := filepath.Join(t.TempDir(), "mydepslog")
	t1 := time.Unix(1, 0)
	t2 := time.Unix(2, 0)

	dl1, err := NewDepsLog(ctx, fname)
	if err != nil {
		t.Errorf("NewDepsLog=_, %v; want nil error", err)
	}
	r, err := dl1.Record(ctx, "out.o", t1, []string{"foo.h", "bar.h"})
	if err != nil || !r {
		t.Errorf("Record=%t, %v; want true, nil error", r, err)
	}
	r, err = dl1.Record(ctx, "out2.o", t2, []string{"foo.h", "bar2.h"})
	if err != nil || !r {
		t.Errorf("Record=%t, %v; want true, nil error", r, err)
	}
	deps, mtime, err := dl1.Get(ctx, "out.o")
	want := []string{"foo.h", "bar.h"}
	if !cmp.Equal(deps, want) || mtime != t1 || err != nil {
		t.Errorf("Get=%v, %v, %v; want %v, %v, nil", deps, mtime, err, want, t1)
	}
	dl1.Close()

	dl2, err := NewDepsLog(ctx, fname)
	if err != nil {
		t.Errorf("NewDepsLog=_, %v; want nil error", err)
	}
	if !cmp.Equal(dl1.paths, dl2.paths) {
		t.Errorf("dl2.paths=%v, want %v", dl2.paths, dl1.paths)
	}
	if len(dl1.deps) != len(dl2.deps) {
		t.Errorf("len(dl2.deps)=%v, want %v", len(dl2.deps), len(dl1.deps))
	}
	cmpDeps := cmp.Comparer(func(x, y *depsRecord) bool {
		if x == nil && y == nil {
			return true
		}
		if (x == nil && y != nil) || (x != nil && y == nil) {
			return false
		}
		if x.mtime != y.mtime {
			return false
		}
		if !cmp.Equal(x.inputs, y.inputs) {
			return false
		}
		return true
	})
	for i, dep1 := range dl1.deps {
		dep2 := dl2.deps[i]
		if !cmp.Equal(dep1, dep2, cmpDeps) {
			t.Errorf("dl2.deps[%d]=%v, want %v", i, dl2.deps[i], dl1.deps[i])
		}
	}
}
