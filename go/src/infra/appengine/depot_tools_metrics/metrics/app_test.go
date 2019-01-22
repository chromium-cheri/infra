// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"strings"
	"testing"
)

func TestExtractsMetrics(t *testing.T) {
	jsonInput := strings.NewReader(
		`{"format_version": 1,
		  "python_version": "2.7.13",
		  "git_version": "2.18.1",
		  "execution_time": 1000,
		  "timestamp": 0,
		  "exit_code": 0,
		  "command": "gclient config",
		  "depot_tools_age": 1234,
		  "host_arch": "x86",
		  "host_os": "linux"}`)
	expectedStrings := map[string]string{
		"python_version": "2.7.13",
		"git_version":    "2.18.1",
		"command":        "gclient config",
		"host_arch":      "x86",
		"host_os":        "linux",
	}
	expectedNumbers := map[string]float64{
		"format_version":  1,
		"execution_time":  1000,
		"timestamp":       0,
		"exit_code":       0,
		"depot_tools_age": 1234,
	}

	m, err := extractMetrics(jsonInput)
	if err != nil {
		t.Fatalf("extractMetrics failed unexpectedly with %v\n", err)
	}
	for k, v := range expectedStrings {
		if actualV, ok := m[k].(string); !ok {
			t.Errorf("Field %v not found, or has the wrong type.", k)
		} else if actualV != v {
			t.Errorf("Unexpected value for %v: expected=%v got=%v\n", k, v, actualV)
		} else {
			delete(m, k)
		}
	}
	for k, v := range expectedNumbers {
		if actualV, ok := m[k].(float64); !ok {
			t.Errorf("Field %v not found, or has the wrong type.", k)
		} else if actualV != v {
			t.Errorf("Unexpected value for %v: expected=%v got=%v\n", k, v, actualV)
		} else {
			delete(m, k)
		}
	}
	if len(m) != 0 {
		t.Errorf("Unexpected extra fields: %v\n", m)
	}
}

func TestUpdatesLegacyMetrics(t *testing.T) {
	jsonInput := strings.NewReader(
		`{"python_version": "2.7.13",
		  "git_version": "2.18.1",
		  "execution_time": 1000,
		  "timestamp": 1,
		  "exit_code": 0,
		  "command": "gclient config",
		  "depot_tools_age": 2,
		  "host_arch": "x86",
		  "host_os": "linux"}`)
	expectedStrings := map[string]string{
		"python_version": "2.7.13",
		"git_version":    "2.18.1",
		"command":        "gclient config",
		"host_arch":      "x86",
		"host_os":        "linux",
	}
	expectedNumbers := map[string]float64{
		"execution_time":  1000,
		"timestamp":       1 << 19,
		"exit_code":       0,
		"depot_tools_age": 2 << 19,
	}

	m, err := extractMetrics(jsonInput)
	if err != nil {
		t.Fatalf("extractMetrics failed unexpectedly with %v\n", err)
	}
	for k, v := range expectedStrings {
		if actualV, ok := m[k].(string); !ok {
			t.Errorf("Field %v not found, or has the wrong type.", k)
		} else if actualV != v {
			t.Errorf("Unexpected value for %v: expected=%v got=%v\n", k, v, actualV)
		} else {
			delete(m, k)
		}
	}
	for k, v := range expectedNumbers {
		if actualV, ok := m[k].(float64); !ok {
			t.Errorf("Field %v not found, or has the wrong type.", k)
		} else if actualV != v {
			t.Errorf("Unexpected value for %v: expected=%v got=%v\n", k, v, actualV)
		} else {
			delete(m, k)
		}
	}
	if len(m) != 0 {
		t.Errorf("Unexpected extra fields: %v\n", m)
	}
}

func TestRejectsUnknownFields(t *testing.T) {
	jsonInput := strings.NewReader(`{"unknown_field": 5.14}`)
	_, err := extractMetrics(jsonInput)
	if err == nil {
		t.Errorf("Expected extractMetrics to fail on unknown fields.")
	}
}

func TestRejectsUnknownCommands(t *testing.T) {
	jsonInput := strings.NewReader(`{"command": "foo"}`)
	_, err := extractMetrics(jsonInput)
	if err == nil {
		t.Errorf("Expected extractMetrics to fail on unknown command 'foo'.")
	}
}
