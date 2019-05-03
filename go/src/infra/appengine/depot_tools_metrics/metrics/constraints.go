// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"fmt"
	"sort"

	"infra/appengine/depot_tools_metrics/schema"
)

func checkConstraints(m schema.Metrics) error {
	for _, argument := range m.Arguments {
		if !contains(knownArguments, argument) {
			return fmt.Errorf("Unknown argument: %v\n", argument)
		}
	}
	if !contains(knownCommands, m.Command) {
		return fmt.Errorf("Unknown command: %v\n", m.Command)
	}
	if m.DepotToolsAge < 0 {
		return fmt.Errorf("Invalid depot_tools age: %v\n", m.DepotToolsAge)
	}
	if m.ExecutionTime < 0 {
		return fmt.Errorf("Invalid execution_time: %v\n", m.ExecutionTime)
	}
	if !contains(knownArchs, m.HostArch) {
		return fmt.Errorf("Unknown architecture: %v\n", m.HostArch)
	}
	if !contains(knownOSs, m.HostOs) {
		return fmt.Errorf("Unknown OS: %v\n", m.HostOs)
	}
	for _, projectURL := range m.ProjectUrls {
		if !contains(knownProjectURLs, projectURL) {
			return fmt.Errorf("Unknown project URL: %v\n", projectURL)
		}
	}
	if !pythonVersionRegex.MatchString(m.PythonVersion) {
		return fmt.Errorf("Invalid python version: %v\n", m.PythonVersion)
	}
	if m.Timestamp < 0 {
		return fmt.Errorf("Invalid timestamp: %v\n", m.Timestamp)
	}
	for _, httpRequest := range m.HttpRequests {
		if err := checkHTTPRequestConstraints(*httpRequest); err != nil {
			return err
		}
	}
	if !gitVersionRegex.MatchString(m.GitVersion) {
		return fmt.Errorf("Invalid git version: %v\n", m.GitVersion)
	}
	for _, subCommand := range m.SubCommands {
		if err := checkSubCommandConstraints(*subCommand); err != nil {
			return err
		}
	}
	if m.MetricsVersion < 0 {
		return fmt.Errorf("Invalid metrics version: %v\n", m.MetricsVersion)
	}
	return nil
}

func checkSubCommandConstraints(c schema.SubCommand) error {
	if !contains(knownSubCommands, c.Command) {
	}
	for _, argument := range c.Arguments {
		if !contains(knownSubCommandArguments, argument) {
			return fmt.Errorf("Unknown sub-command argument: %v\n", argument)
		}
	}
	if c.ExecutionTime < 0 {
		return fmt.Errorf("Invalid sub-command execution time: %v\n", c.ExecutionTime)
	}
	return nil
}

func checkHTTPRequestConstraints(r schema.HttpRequest) error {
	if !contains(knownHTTPHosts, r.Host) {
		return fmt.Errorf("Unknown HTTP host: %v\n", r.Host)
	}
	if !contains(knownHTTPMethods, r.Method) {
		return fmt.Errorf("Unknown HTTP method: %v\n", r.Method)
	}
	if !contains(knownHTTPPaths, r.Path) {
		return fmt.Errorf("Unknown HTTP path: %v\n", r.Path)
	}
	for _, argument := range r.Arguments {
		if !contains(knownHTTPArguments, argument) {
			return fmt.Errorf("Unknown HTTP argument: %v\n", argument)
		}
	}
	if r.Status < 200 || 599 < r.Status {
		return fmt.Errorf("Invalid HTTP status: %v\n", r.Status)
	}
	if r.ResponseTime < 0 {
		return fmt.Errorf("Invalid response time: %v\n", r.ResponseTime)
	}
	return nil
}

func contains(a []string, x string) bool {
	i := sort.SearchStrings(a, x)
	return i < len(a) && a[i] == x
}
