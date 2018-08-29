// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package annotations

import (
	"bytes"
	"testing"
)

func TestBuildStep(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	BuildStep(&b, "foo")
	got := b.String()
	want := "@@@BUILD_STEP foo@@@\n"
	if got != want {
		t.Errorf(`BuildStep("foo") -> %#v; want %#v`, got, want)
	}
}

func TestSeedStep(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	SeedStep(&b, "foo")
	got := b.String()
	want := "@@@SEED_STEP foo@@@\n"
	if got != want {
		t.Errorf(`SeedStep("foo") -> %#v; want %#v`, got, want)
	}
}

func TestStepCursor(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	StepCursor(&b, "foo")
	got := b.String()
	want := "@@@STEP_CURSOR foo@@@\n"
	if got != want {
		t.Errorf(`StepCursor("foo") -> %#v; want %#v`, got, want)
	}
}

func TestStepLink(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	StepLink(&b, "foo", "http://example.com")
	got := b.String()
	want := "@@@STEP_LINK@foo@http://example.com@@@\n"
	if got != want {
		t.Errorf(`StepLink("foo", "http://example.com") -> %#v; want %#v`, got, want)
	}
}

func TestStepStarted(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	StepStarted(&b)
	got := b.String()
	want := "@@@STEP_STARTED@@@\n"
	if got != want {
		t.Errorf(`StepStarted() -> %#v; want %#v`, got, want)
	}
}

func TestStepClosed(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	StepClosed(&b)
	got := b.String()
	want := "@@@STEP_CLOSED@@@\n"
	if got != want {
		t.Errorf(`StepClosed() -> %#v; want %#v`, got, want)
	}
}
