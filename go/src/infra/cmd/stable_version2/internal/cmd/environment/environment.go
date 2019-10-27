// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package environment

import (
	"fmt"
)

// Environment is a collection of hostnames of external dependencies,
// branch names, and paths with repositories that control where
// upstream client looks for file contents
type Environment struct {
	GerritHost  string
	GitilesHost string
	Project     string
	Branch      string
	Path        string
}

// Prod is Production values for the location of different services
var Prod = &Environment{
	GerritHost:  "chrome-internal-review.googlesource.com",
	GitilesHost: "chrome-internal.googlesource.com",
	Project:     "chromeos/infra/config",
	Branch:      "master",
	Path:        "lab_platform/stable_version_data/stable_versions.json",
}

// take a string and produce a *string
// this function is only intended to when the *string is returns is being
// used as an option type
func strptr(s string) *string {
	return &s
}

// OfMap converts a string map into an environment
func OfMap(m map[string]string) (*Environment, error) {
	out := &Environment{}
	var missing *string
	if item, ok := m["gerrit"]; ok {
		out.GerritHost = item
	} else {
		missing = strptr("gerrit")
	}
	if item, ok := m["gitiles"]; ok {
		out.GitilesHost = item
	} else {
		missing = strptr("gitiles")
	}
	if item, ok := m["project"]; ok {
		out.Project = item
	} else {
		missing = strptr("project")
	}
	if item, ok := m["branch"]; ok {
		out.Branch = item
	} else {
		missing = strptr("branch")
	}
	if item, ok := m["path"]; ok {
		out.Path = item
	} else {
		missing = strptr("path")
	}
	if missing != nil {
		return nil, fmt.Errorf("missing key: %s", *missing)
	}
	return out, nil
}

// OfMapOrPanic does the same thing as OfMap but panics on error
func OfMapOrPanic(m map[string]string) *Environment {
	out, err := OfMap(m)
	if err != nil {
		panic(err)
	}
	return out
}

// ValidateEnvironment determines whether an environment struct is well-formed or not.
// returns error if any of the fields unexpectedly have zero values.
func ValidateEnvironment(env *Environment) error {
	if env == nil {
		return fmt.Errorf("env cannot be nil")
	}
	if env.GerritHost == "" {
		return fmt.Errorf("env.GerritHost cannot be empty")
	}
	if env.Project == "" {
		return fmt.Errorf("env.Project cannot be empty")
	}
	if env.Branch == "" {
		return fmt.Errorf("env.Branch cannot be empty")
	}
	if env.Path == "" {
		return fmt.Errorf("env.Path cannot be empty")
	}
	return nil
}
