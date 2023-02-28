// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hashfs_test

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/build/siso/hashfs"
)

func TestLoadSave(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	fname := filepath.Join(dir, ".siso_fs_state")

	t.Logf("initial load")
	state, err := hashfs.Load(ctx, fname)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load(...)=%v, %v; want %v", state, err, fs.ErrNotExist)
	}

	t.Logf("initial save")
	state = &hashfs.State{}
	err = hashfs.Save(ctx, fname, state)
	if err != nil {
		t.Errorf("Save(...)=%v; want nil", err)
	}

	t.Logf("second load")
	state, err = hashfs.Load(ctx, fname)
	if err != nil {
		t.Errorf("Load(...)=%v, %v; want nil err", state, err)
	}
	want := &hashfs.State{}
	if diff := cmp.Diff(want, state); diff != "" {
		t.Errorf("Load(...) diff -want +got:\n%s", diff)
	}

}
