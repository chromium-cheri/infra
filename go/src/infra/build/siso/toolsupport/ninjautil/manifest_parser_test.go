// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParser_Empty(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "input"), nil, 0644)
	if err != nil {
		t.Fatal(err)
	}

	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "input")
	if err != nil {
		t.Errorf("Load %v", err)
	}
}

func TestParser_Rules(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "input"), []byte(`
rule cat
  command = cat $in > $out
rule date
  command = date > $out
build result: cat in_1.cc in-2.O
`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "input")
	if err != nil {
		t.Fatalf("Load %v", err)
	}
	node, ok := state.LookupNodeByPath("result")
	if !ok {
		t.Fatalf("missing result")
	}
	edge, ok := node.InEdge()
	if !ok {
		t.Fatalf("no inEdge for result")
	}
	if edge.RuleName() != "cat" {
		t.Errorf("RuleName=%q; want=%q", edge.RuleName(), "cat")
	}
	cmd := edge.RawBinding("command")
	want := "cat $in > $out"
	if cmd != want {
		t.Errorf("rule cat command=%q; want=%q", cmd, want)
	}
}

func TestParser_EscapedPath(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "build.ninja"), []byte(`
rule echo
  command = echo $in > $out
build $:all: phony out
build out: echo foo$ bar $
 bar$:baz
`), 0644)
	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "build.ninja")
	if err != nil {
		t.Fatalf("Load %v", err)
	}
	node, ok := state.LookupNodeByPath(":all")
	if !ok {
		t.Fatalf("missing :all")
	}
	edge, ok := node.InEdge()
	if !ok {
		t.Fatalf("no inEdge for :all")
	}
	if edge.RuleName() != "phony" {
		t.Errorf("RuleName=%q; want=%q", edge.RuleName(), "phony")
	}
	ins := edge.Inputs()
	if len(ins) != 1 {
		t.Fatalf("ins=%d; want=1", len(ins))
	}
	if ins[0].Path() != "out" {
		t.Errorf("ins[0]=%q; want=%q", ins[0].Path(), "out")
	}
	edge, ok = ins[0].InEdge()
	if !ok {
		t.Fatalf("no inEdge for %q", ins[0].Path())
	}
	if edge.RuleName() != "echo" {
		t.Errorf("RuleName=%q; want=%q", edge.RuleName(), "echo")
	}
	ins = edge.Inputs()
	if len(ins) != 2 {
		t.Fatalf("ins=%d; want=2", len(ins))
	}
	if ins[0].Path() != "foo bar" {
		t.Errorf("ins[0]=%q; want=%q", ins[0].Path(), "foo bar")
	}
	if ins[1].Path() != "bar:baz" {
		t.Errorf("ins[1]=%q; want=%q", ins[1].Path(), "bar:baz")
	}
}

func TestParser_Binding(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "build.ninja"), []byte(`
rule gen_buildflags
  rspfile = ${out}.rsp
  rspcontent = -flags DCHECK_IS_CONFIGURABLE=false
  command = python3 ../../build/write_buildflag_header.py --output ${out} --rulename //base$:debugging_buildflags --gen-dir gen --definitions ${rspfile}
  restat = 1

build gen/base/debug/debugging_buildflags.h $
 : gen_buildflags $
  | $
    ../../build/write_buildflag_header.py
`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "build.ninja")
	if err != nil {
		t.Fatalf("Load %v", err)
	}
	node, ok := state.LookupNodeByPath("gen/base/debug/debugging_buildflags.h")
	if !ok {
		t.Fatalf("missing gen/base/debug/debugging_buildflags.h")
	}
	edge, ok := node.InEdge()
	if !ok {
		t.Fatalf("no inEdge for gen/base/debug/debugging_buildflags.h")
	}
	if edge.RuleName() != "gen_buildflags" {
		t.Errorf("RuleName=%q; want=%q", edge.RuleName(), "gen_buildflags")
	}
	if got, want := edge.Binding("rspfile"), "gen/base/debug/debugging_buildflags.h.rsp"; got != want {
		t.Errorf("rspfile=%q; want=%q", got, want)
	}
	if got, want := edge.Binding("rspcontent"), "-flags DCHECK_IS_CONFIGURABLE=false"; got != want {
		t.Errorf("rspcontent=%q; want=%q", got, want)
	}
	if got, want := edge.Binding("command"), "python3 ../../build/write_buildflag_header.py --output gen/base/debug/debugging_buildflags.h --rulename //base:debugging_buildflags --gen-dir gen --definitions gen/base/debug/debugging_buildflags.h.rsp"; got != want {
		t.Errorf("command=%q; want=%q", got, want)
	}
}

func TestParser_Dupbuild_Error(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "build.ninja"), []byte(`
rule cat
  command = cat $in > $out
build b: cat a
build b: cat c
`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "build.ninja")
	var wantErr multipleRulesError
	if !errors.As(err, &wantErr) {
		t.Errorf("p.Load() got: %v; want: %v", err, wantErr)
	}
}

func TestParser_ConcurrentSubninja(t *testing.T) {
	origLoaderConcurrency := loaderConcurrency
	loaderConcurrency = 8
	defer func() { loaderConcurrency = origLoaderConcurrency }()
	ctx := context.Background()
	dir := t.TempDir()

	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)

	write := func(fname, content string) {
		t.Helper()
		fname = filepath.Join(dir, fname)
		err := os.MkdirAll(filepath.Dir(fname), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(fname, []byte(content), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	write("build.ninja", `
subninja a/build.ninja
subninja b/build.ninja
subninja c/build.ninja
subninja d/build.ninja
subninja e/build.ninja
subninja f/build.ninja
subninja g/build.ninja
subninja h/build.ninja
subninja i/build.ninja
`)

	for _, d := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		write(fmt.Sprintf("%s/build.ninja", d), fmt.Sprintf(`
subninja %[1]s/a/build.ninja
subninja %[1]s/a/build.ninja
subninja %[1]s/b/build.ninja
subninja %[1]s/c/build.ninja
subninja %[1]s/d/build.ninja
subninja %[1]s/e/build.ninja
subninja %[1]s/f/build.ninja
subninja %[1]s/g/build.ninja
subninja %[1]s/h/build.ninja
subninja %[1]s/i/build.ninja
`, d))
		write(fmt.Sprintf("%s/a/build.ninja", d), "")
		write(fmt.Sprintf("%s/b/build.ninja", d), "")
		write(fmt.Sprintf("%s/c/build.ninja", d), "")
		write(fmt.Sprintf("%s/d/build.ninja", d), "")
		write(fmt.Sprintf("%s/e/build.ninja", d), "")
		write(fmt.Sprintf("%s/f/build.ninja", d), "")
		write(fmt.Sprintf("%s/g/build.ninja", d), "")
		write(fmt.Sprintf("%s/h/build.ninja", d), "")
		write(fmt.Sprintf("%s/i/build.ninja", d), "")
	}

	err := p.Load(ctx, "build.ninja")
	if err != nil {
		t.Fatal(err)
	}
}

func TestParser_Validation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "input"), []byte(`
rule cat
   command = cat $in > $out
build foo: cat bar |@ baz baz2
`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	p := NewManifestParser(state)
	p.SetWd(dir)
	err = p.Load(ctx, "input")
	if err != nil {
		t.Errorf("Load %v", err)
	}
	node, ok := state.LookupNodeByPath("foo")
	if !ok {
		t.Fatalf("foo not found")
	}
	edge, ok := node.InEdge()
	if !ok {
		t.Fatalf("no inEdge of foo")
	}
	validations := edge.Validations()
	var got []string
	for _, v := range validations {
		got = append(got, v.Path())
	}
	want := []string{"baz", "baz2"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("validations for foo: -want +got:\n%s", diff)
	}
}
