// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/cros/recovery/logger/metricsink"
)

// TestNewMetrics verifies that the default metrics logger writes a serialized message to
// the provided logger at the debug level.
func TestNewMetrics(t *testing.T) {
	expected := (`` +
		`{` + "\n" +
		`    "name": "a",` + "\n" +
		`    "kind": "b"` + "\n" +
		`}`)
	actual := ""
	l := NewMetrics(newFakeLogger(func(level string, format string, args []interface{}) {
		if level != "debug" {
			t.Errorf("expected log level to be \"debug\" not %q", level)
		}
		if len(args) == 1 {
			actual, _ = args[0].(string)
		}
	}))

	l.RecordAction(&metricsink.Action{
		Name: "a",
		Kind: "b",
	})

	if diff := cmp.Diff(expected, actual, cmp.AllowUnexported(metricsink.Action{})); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
