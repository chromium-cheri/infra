// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parser

import (
	"encoding/json"
	"fmt"
)

// UnmarshalJSON enforces restrictions for GitVersion.
func (v *GitVersion) UnmarshalJSON(data []byte) error {
	var version string
	err := json.Unmarshal(data, &version)
	if err != nil {
		return err
	}
	if !gitVersionRegex.MatchString(version) {
		return fmt.Errorf("Invalid git version: %v", version)
	}
	*v = GitVersion(version)
	return nil
}

// UnmarshalJSON enforces restrictions for HTTPStatus.
func (s *HTTPStatus) UnmarshalJSON(data []byte) error {
	var status int
	err := json.Unmarshal(data, &status)
	if err != nil {
		return err
	}
	if status < 200 || 599 < status {
		return fmt.Errorf("Invalid HTTP status: %v", status)
	}
	*s = HTTPStatus(status)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownArch.
func (a *KnownArch) UnmarshalJSON(data []byte) error {
	var arch string
	err := json.Unmarshal(data, &arch)
	if err != nil {
		return err
	}
	if !contains(knownArchs, arch) {
		return fmt.Errorf("Unknown arch: %v", arch)
	}
	*a = KnownArch(arch)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownArgument.
func (a *KnownArgument) UnmarshalJSON(data []byte) error {
	var argument string
	err := json.Unmarshal(data, &argument)
	if err != nil {
		return err
	}
	if !contains(knownArguments, argument) {
		return fmt.Errorf("Unknown argument: %v", argument)
	}
	*a = KnownArgument(argument)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownCommand.
func (c *KnownCommand) UnmarshalJSON(data []byte) error {
	var command string
	err := json.Unmarshal(data, &command)
	if err != nil {
		return err
	}
	if !contains(knownCommands, command) {
		return fmt.Errorf("Unknown command: %v", command)
	}
	*c = KnownCommand(command)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownHTTPArgument.
func (a *KnownHTTPArgument) UnmarshalJSON(data []byte) error {
	var argument string
	err := json.Unmarshal(data, &argument)
	if err != nil {
		return err
	}
	if !contains(knownHTTPArguments, argument) {
		return fmt.Errorf("Unknown HTTP argument: %v", argument)
	}
	*a = KnownHTTPArgument(argument)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownHTTPHost.
func (h *KnownHTTPHost) UnmarshalJSON(data []byte) error {
	var host string
	err := json.Unmarshal(data, &host)
	if err != nil {
		return err
	}
	if !contains(knownHTTPHosts, host) {
		return fmt.Errorf("Unknown HTTP host: %v", host)
	}
	*h = KnownHTTPHost(host)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownHTTPMethod.
func (h *KnownHTTPMethod) UnmarshalJSON(data []byte) error {
	var method string
	err := json.Unmarshal(data, &method)
	if err != nil {
		return err
	}
	if !contains(knownHTTPMethods, method) {
		return fmt.Errorf("Unknown HTTP method: %v", method)
	}
	*h = KnownHTTPMethod(method)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownHTTPPath.
func (h *KnownHTTPPath) UnmarshalJSON(data []byte) error {
	var path string
	err := json.Unmarshal(data, &path)
	if err != nil {
		return err
	}
	if !contains(knownHTTPPaths, path) {
		return fmt.Errorf("Unknown HTTP path: %v", path)
	}
	*h = KnownHTTPPath(path)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownOS.
func (o *KnownOS) UnmarshalJSON(data []byte) error {
	var os string
	err := json.Unmarshal(data, &os)
	if err != nil {
		return err
	}
	if !contains(knownOSs, os) {
		return fmt.Errorf("Unknown OS: %v", os)
	}
	*o = KnownOS(os)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownProjectURL.
func (p *KnownProjectURL) UnmarshalJSON(data []byte) error {
	var projectURL string
	err := json.Unmarshal(data, &projectURL)
	if err != nil {
		return err
	}
	if !contains(knownProjectURLs, projectURL) {
		return fmt.Errorf("Unknown project URL: %v", projectURL)
	}
	*p = KnownProjectURL(projectURL)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownSubCommand.
func (s *KnownSubCommand) UnmarshalJSON(data []byte) error {
	var subCommand string
	err := json.Unmarshal(data, &subCommand)
	if err != nil {
		return err
	}
	if !contains(knownSubCommands, subCommand) {
		return fmt.Errorf("Unknown sub command: %v", subCommand)
	}
	*s = KnownSubCommand(subCommand)
	return nil
}

// UnmarshalJSON enforces restrictions for KnownSubCommandArgument.
func (s *KnownSubCommandArgument) UnmarshalJSON(data []byte) error {
	var subCommandArgument string
	err := json.Unmarshal(data, &subCommandArgument)
	if err != nil {
		return err
	}
	if !contains(knownSubCommandArguments, subCommandArgument) {
		return fmt.Errorf("Unknown sub command argument: %v", subCommandArgument)
	}
	*s = KnownSubCommandArgument(subCommandArgument)
	return nil
}

// UnmarshalJSON enforces restrictions for MetricsVersion.
func (v *MetricsVersion) UnmarshalJSON(data []byte) error {
	var version int
	err := json.Unmarshal(data, &version)
	if err != nil {
		return err
	}
	if version < 0 {
		return fmt.Errorf("Invalid metrics version: %v", version)
	}
	*v = MetricsVersion(version)
	return nil
}

// UnmarshalJSON enforces restrictions for PythonVersion.
func (v *PythonVersion) UnmarshalJSON(data []byte) error {
	var version string
	err := json.Unmarshal(data, &version)
	if err != nil {
		return err
	}
	if !pythonVersionRegex.MatchString(version) {
		return fmt.Errorf("Invalid python version: %v", version)
	}
	*v = PythonVersion(version)
	return nil
}

// UnmarshalJSON enforces restrictions for TimeMs.
func (t *TimeMs) UnmarshalJSON(data []byte) error {
	var time float64
	err := json.Unmarshal(data, &time)
	if err != nil {
		return err
	}
	if time < 0 {
		return fmt.Errorf("Invalid time: %v", time)
	}
	*t = TimeMs(time)
	return nil
}
