// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninja

import (
	"context"
	"infra/build/siso/build"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestBuild_DepsMSVC(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	t.Run("first", func(t *testing.T) {
		setupFiles(t, dir, map[string]string{
			"build/config/siso/main.star": `
load("@builtin//struct.star", "module")
def init(ctx):
  return module(
    "config",
    step_config = "{}",
    filegroups = {},
    handlers = {},
  )
`,
			"out/siso/build.ninja": `
rule cxx
   command = python3 ../../third_party/llvm-build/Release+Asserts/bin/clang-cl.py /showIncludes:user /TP ${in} /Fo${out}
   deps = msvc

build foo.o: cxx ../../base/foo.cc
build all: phony foo.o
`,
			"base/foo.cc": `
#include "foo.h"
`,
			"base/foo.h": `
#include "other.h"
`,
			"base/other.h": "",

			"third_party/llvm-build/Release+Asserts/bin/clang-cl.py": `
print("Note: including file: ../../base/foo.h")
print("Note: including file:   ../../base/other.h")
with open("foo.o", "w") as f:
  f.write("")
`,
		})

		opt, graph := setupBuild(ctx, t, dir)
		opt.UnitTest = true

		b, err := build.New(ctx, graph, opt)
		if err != nil {
			t.Fatal(err)
		}
		err = b.Build(ctx, "build", "all")
		if err != nil {
			t.Fatalf(`b.Build(ctx, "build", "all")=%v; want nil err`, err)
		}
	})

	t.Run("first_check_deps", func(t *testing.T) {
		depsLog := openDepsLog(ctx, t, dir)
		deps, mtime, err := depsLog.Get(ctx, "foo.o")
		if err != nil {
			t.Fatalf(`depsLog.Get(ctx, "foo.o")=%v, %v, %v; want nil err`, deps, mtime, err)
		}
		want := []string{
			"../../base/foo.h",
			"../../base/other.h",
			"../../base/foo.cc",
		}
		if diff := cmp.Diff(want, deps); diff != "" {
			t.Errorf("deps for foo.o: diff -want +got:\n%s", diff)
		}
	})

	t.Run("second", func(t *testing.T) {
		setupFiles(t, dir, map[string]string{
			"out/siso/build.ninja": `
rule cxx
   command = python3 ../../third_party/llvm-build/Release+Asserts/bin/clang-cl.py /showIncludes:user /TP ${in} /Fo${out}
   deps = msvc

build foo.o: cxx ../../base/foo.cc
build all: phony foo.o
`,
			"base/foo.h": `
#include "other2.h"
`,
			"base/other2.h": "",

			"third_party/llvm-build/Release+Asserts/bin/clang-cl.py": `
print("Note: including file: ../../base/foo.h")
print("Note: including file:   ../../base/other2.h")
with open("foo.o", "w") as f:
  f.write("")
`,
		})
		err := os.Remove(filepath.Join(dir, "base/other.h"))
		if err != nil {
			t.Fatal(err)
		}
		opt, graph := setupBuild(ctx, t, dir)
		opt.UnitTest = true

		b, err := build.New(ctx, graph, opt)
		if err != nil {
			t.Fatal(err)
		}
		err = b.Build(ctx, "build", "all")
		if err != nil {
			t.Fatalf(`b.Build(ctx, "build", "all")=%v; want nil err`, err)
		}
	})

	t.Run("second_check_deps", func(t *testing.T) {
		depsLog := openDepsLog(ctx, t, dir)
		deps, mtime, err := depsLog.Get(ctx, "foo.o")
		if err != nil {
			t.Fatalf(`depsLog.Get(ctx, "foo.o")=%v, %v, %v; want nil err`, deps, mtime, err)
		}
		want := []string{
			"../../base/foo.h",
			"../../base/other2.h",
			"../../base/foo.cc",
		}
		if diff := cmp.Diff(want, deps); diff != "" {
			t.Errorf("deps for foo.o: diff -want +got:\n%s", diff)
		}
	})
}
