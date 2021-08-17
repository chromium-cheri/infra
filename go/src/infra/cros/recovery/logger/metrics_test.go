// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestNewMetrics verifies that the default metrics logger writes a serialized message to
// the provided logger at the debug level.
func TestNewMetrics(t *testing.T) {
	expected := []string{
		(`` +
			`{` + "\n" +
			`    "name": "a",` + "\n" +
			`    "kind": "b",` + "\n" +
			`    "swarming_task_id": "",` + "\n" +
			`    "asset_tag": "",` + "\n" +
			`    "start_time": 0,` + "\n" +
			`    "stop_time": 0,` + "\n" +
			`    "create_time": 0,` + "\n" +
			`    "status": "",` + "\n" +
			`    "fail_reason": "",` + "\n" +
			`    "observations": [` + "\n" +
			`        {` + "\n" +
			`            "name": "c",` + "\n" +
			`            "action_name": "",` + "\n" +
			`            "metric_kind": "",` + "\n" +
			`            "value_type": "",` + "\n" +
			`            "value": ""` + "\n" +
			`        }` + "\n" +
			`    ]` + "\n" +
			`}` + "\n"),
	}
	var actual []string
	l := NewMetrics(newFakeLogger(func(level string, format string, args []interface{}) {
		if level != "debug" {
			t.Errorf("expected log level to be \"debug\" not %q", level)
		}
		actual = append(actual, fmt.Sprintf(format, args...))
	}))

	l.Record(
		&Action{
			Name: "a",
			Kind: "b",
			Observations: []*Observation{
				{
					Name: "c",
				},
			},
		},
	)

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
