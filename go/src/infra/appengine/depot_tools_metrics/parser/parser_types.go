// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parser

import (
	"encoding/json"
)

// The types below are used to enforce enums and bounds on the fields parsed
// from the JSON metrics report.

// GitVersion is a string that matches gitVersionRegex.
type GitVersion string

// HTTPStatus is an integer that contains a valid HTTP status (in [200 .. 599]).
type HTTPStatus int

// KnownArch is a string included in knownArchs.
type KnownArch string

// KnownArgument is a string included in knownArguments.
type KnownArgument string

// KnownCommand is a string included in knownCommands.
type KnownCommand string

// KnownHTTPArgument is a string included in knownHTTPArguments.
type KnownHTTPArgument string

// KnownHTTPHost is a string included in KnownHTTPHosts.
type KnownHTTPHost string

// KnownHTTPMethod is a string included in KnownHTTPMethods.
type KnownHTTPMethod string

// KnownHTTPPath is a string included in KnownHTTPPaths.
type KnownHTTPPath string

// KnownOS is a string included in KnownOSs.
type KnownOS string

// KnownProjectURL is a string included in KnownProjectURLs.
type KnownProjectURL string

// KnownSubCommand is a string included in KnownSubCommands.
type KnownSubCommand string

// KnownSubCommandArgument is a string included in KnownSubCommandArguments.
type KnownSubCommandArgument string

// MetricsVersion is an integer greater than 0 encoding the version of the
// reported metrics.
type MetricsVersion int

// PythonVersion is a string that matches pythonVersionRegex.
type PythonVersion string

// TimeMs is a float64 greater to or equal than 0.
type TimeMs float64

// SubCommand collects the information of a sub-command execution.
type SubCommand struct {
	Command       KnownSubCommand           `json:"command"`
	Arguments     []KnownSubCommandArgument `json:"arguments"`
	ExecutionTime TimeMs                    `json:"execution_time"`
	ExitCode      int                       `json:"exit_code"`
}

// HTTPRequest collects the information of a HTTP request.
type HTTPRequest struct {
	Host         KnownHTTPHost       `json:"host"`
	Method       KnownHTTPMethod     `json:"method"`
	Path         KnownHTTPPath       `json:"path"`
	Arguments    []KnownHTTPArgument `json:"arguments"`
	Status       HTTPStatus          `json:"status"`
	ResponseTime TimeMs              `json:"response_time"`
}

// Metrics collects all the information collected from the JSON report.
type Metrics struct {
	MetricsVersion MetricsVersion    `json:"metrics_version"`
	Timestamp      TimeMs            `json:"timestamp"`
	Command        KnownCommand      `json:"command"`
	Arguments      []KnownArgument   `json:"arguments"`
	ProjectURLs    []KnownProjectURL `json:"project_urls"`
	ExecutionTime  TimeMs            `json:"execution_time"`
	ExitCode       int               `json:"exit_code"`
	HostOS         KnownOS           `json:"host_os"`
	HostArch       KnownArch         `json:"host_arch"`
	DepotToolsAge  TimeMs            `json:"depot_tools_age"`
	PythonVersion  PythonVersion     `json:"python_version"`
	GitVersion     GitVersion        `json:"git_version"`
	SubCommands    []SubCommand      `json:"sub_commands"`
	HTTPRequests   []HTTPRequest     `json:"http_requests"`
}
