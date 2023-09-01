// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninja

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"infra/build/siso/build"
	"infra/build/siso/hashfs"
)

func TestBuild_RemovedArtifact(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	t.Run("first", func(t *testing.T) {
		setupFiles(t, dir, map[string]string{
			"build/config/siso/main.star": minMainStar,
			"out/siso/build.ninja": `
rule gen1
  command = python3 ../../tools/gen.py --output=${out}
build output1: gen1

rule gen2
  command = python3 ../../tools/gen.py --input=${in} --output=${out}
build output2: gen2 output1

build all: phony output2
`,
			"tools/gen.py": `
import os
import sys

input = None
output = None
for arg in sys.argv:
  print(arg)
  if arg.startswith('--input='):
    input = arg.removeprefix('--input=')
    print('input=' + input)
  if arg.startswith('--output='):
    output = arg.removeprefix('--output=')
    print('output=' + output)

if not output:
  print('no output')
  sys.exit(1)

with open(output, "w") as w:
  if input:
     with open(input) as r:
       w.write(r.read())
  print(os.path.abspath(output) + ' created')
`,
		})

		opt, graph := setupBuild(ctx, t, dir, hashfs.Option{
			StateFile:   ".siso_fs_state",
			OutputLocal: func(context.Context, string) bool { return true },
		})
		opt.UnitTest = true

		b, err := build.New(ctx, graph, opt)
		if err != nil {
			t.Fatal(err)
		}
		err = b.Build(ctx, "build", "all")
		if err != nil {
			t.Fatalf(`b.Build(ctx, "build", "all")=%v; want nil err`, err)
		}
		_, err = os.Stat(filepath.Join(dir, "out/siso/output1"))
		if err != nil {
			t.Errorf("build failed for output1?: %v", err)
		}
		_, err = os.Stat(filepath.Join(dir, "out/siso/output2"))
		if err != nil {
			t.Errorf("build failed for output2?: %v", err)
		}
	})

	t.Logf("remove out/siso/output1 on the disk")
	err := os.Remove(filepath.Join(dir, "out/siso/output1"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("second", func(t *testing.T) {
		opt, graph := setupBuild(ctx, t, dir, hashfs.Option{
			StateFile:   ".siso_fs_state",
			OutputLocal: func(context.Context, string) bool { return true },
		})
		opt.UnitTest = true

		b, err := build.New(ctx, graph, opt)
		if err != nil {
			t.Fatal(err)
		}
		err = b.Build(ctx, "build", "all")
		if err != nil {
			t.Fatalf(`b.Build(ctx, "build", "all")=%v; want nil err`, err)
		}
		_, err = os.Stat(filepath.Join(dir, "out/siso/output1"))
		if err != nil {
			t.Errorf("build failed for output1?: %v", err)
		}
		_, err = os.Stat(filepath.Join(dir, "out/siso/output2"))
		if err != nil {
			t.Errorf("build failed for output2?: %v", err)
		}
	})
}
