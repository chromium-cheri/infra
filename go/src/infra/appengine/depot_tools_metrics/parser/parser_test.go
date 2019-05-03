// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parser

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExtractsMetrics(t *testing.T) {
	jsonInput := strings.NewReader(
		`{"metrics_version": 1,
		  "python_version": "2.7.13",
		  "git_version": "2.18.1",
		  "execution_time": 1000,
		  "timestamp": 5678,
		  "exit_code": 0,
		  "command": "gclient config",
		  "depot_tools_age": 1234,
		  "host_arch": "x86",
		  "host_os": "linux"}`)

	var metrics Metrics
	err := json.NewDecoder(jsonInput).Decode(&metrics)
	if err != nil {
		t.Fatalf("failed unexpectedly with %v\n", err)
	}

	if metrics.MetricsVersion != 1 {
		t.Errorf("unexpected metrics version: %v\n", metrics.MetricsVersion)
	}
	if metrics.Timestamp != 5678 {
		t.Errorf("unexpected timestamp: %v\n", metrics.Timestamp)
	}
	if metrics.Command != "gclient config" {
		t.Errorf("unexpected command: %v\n", metrics.Command)
	}
	if len(metrics.Arguments) != 0 {
		t.Errorf("unexpected arguments: %v\n", metrics.Arguments)
	}
	if len(metrics.ProjectURLs) != 0 {
		t.Errorf("unexpected project urls: %v\n", metrics.ProjectURLs)
	}
	if metrics.ExecutionTime != 1000 {
		t.Errorf("unexpected execution time: %v\n", metrics.ExecutionTime)
	}
	if metrics.ExitCode != 0 {
		t.Errorf("unexpected exit code: %v\n", metrics.ExitCode)
	}
	if metrics.HostOS != "linux" {
		t.Errorf("unexpected host os: %v\n", metrics.HostOS)
	}
	if metrics.HostArch != "x86" {
		t.Errorf("unexpected host arch: %v\n", metrics.HostArch)
	}
	if metrics.DepotToolsAge != 1234 {
		t.Errorf("unexpected depot_tools age: %v\n", metrics.DepotToolsAge)
	}
	if metrics.PythonVersion != "2.7.13" {
		t.Errorf("unexpected python version: %v\n", metrics.PythonVersion)
	}
	if metrics.GitVersion != "2.18.1" {
		t.Errorf("unexpected git version: %v\n", metrics.GitVersion)
	}
	if len(metrics.SubCommands) != 0 {
		t.Errorf("unexpected sub commands: %v\n", metrics.SubCommands)
	}
	if len(metrics.HTTPRequests) != 0 {
		t.Errorf("unexpected http requests: %v\n", metrics.HTTPRequests)
	}
}

func TestRejectsBadReports(t *testing.T) {
	testCases := [][2]string{
		{
			"malformed input",
			`{"metrics_version": }`,
		},
		{
			"non integer format version",
			`{"metrics_version": "foo"}`,
		},
		{
			"invalid metrics_version version",
			`{"metrics_version": -1}`,
		},
		{
			"invalid timestamp",
			`{"timestamp": -1}`,
		},
		{
			"unknown command",
			`{"command": "foo"}`,
		},
		{
			"unknown arguments",
			`{"arguments": ["foo"]}`,
		},
		{
			"invalid execution_time",
			`{"execution_time": -1}`,
		},
		{
			"invalid exit_code",
			`{"exit_code": 3.14159}`,
		},
		{
			"unknown host_os",
			`{"host_os": "foo"}`,
		},
		{
			"unknown host_arch",
			`{"host_arch": "foo"}`,
		},
		{
			"invalid depot_tools_age",
			`{"depot_tools_age": -3}`,
		},
		{
			"invalid python_version",
			`{"python_version": "3.15.15 foo"}`,
		},
		{
			"invalid git_version",
			`{"git_version": "2.18.5 ogle"}`,
		},
		{
			"unknown sub_command command",
			`{"sub_commands": [{"command": "foo"}]}`,
		},
		{
			"unknown sub_command arguments",
			`{"sub_commands": [{"arguments": ["foo"]}]}`,
		},
		{
			"invalid sub_command execution_time",
			`{"sub_commands": [{"execution_time": -1}]}`,
		},
		{
			"invalid sub_command exit_code",
			`{"sub_commands": [{"exit_code": 1.337}]}`,
		},
		{
			"unknown http_requests host",
			`{"http_requests": [{"host": "foo"}]}`,
		},
		{
			"unknown http_requests method",
			`{"http_requests": [{"method": "LEMUR"}]}`,
		},
		{
			"unknown http_requests path",
			`{"http_requests": [{"path": "changes/unknown"}]}`,
		},
		{
			"unknown http_requests arguments",
			`{"http_requests": [{"arguments": ["foo"]}]}`,
		},
		{
			"invalid http_requests status",
			`{"http_requests": [{"status": 666}]}`,
		},
		{
			"invalid http_requests response_time",
			`{"http_requests": [{"response_time": -1.337}]}`,
		},
	}
	for _, testCase := range testCases {
		var metrics Metrics
		jsonInput := strings.NewReader(testCase[1])
		err := json.NewDecoder(jsonInput).Decode(&metrics)
		if err == nil {
			t.Errorf("Expected parsing %v to fail because of %v. Parsed:\n%v",
				testCase[1], testCase[0], metrics)
		}
	}
}
