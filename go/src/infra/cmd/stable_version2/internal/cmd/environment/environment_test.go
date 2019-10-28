// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package environment

import (
	"github.com/google/go-cmp/cmp"
	"testing"
)

func TestEnvironmentOfMap(t *testing.T) {
	m := map[string]string{
		"gerrit":  "xxx-gerrit",
		"gitiles": "xxx-gitiles",
		"project": "xxx-project",
		"branch":  "xxx-branch",
		"path":    "xxx-path",
	}
	env, err := OfMap(m)
	if err != nil {
		t.Errorf("expected map m to produce env %s", err)
	}
	expected := &Environment{
		GerritHost:  "xxx-gerrit",
		GitilesHost: "xxx-gitiles",
		Project:     "xxx-project",
		Branch:      "xxx-branch",
		Path:        "xxx-path",
	}
	diff := cmp.Diff(expected, env)
	if diff != "" {
		t.Errorf("invalid contents of map: %s", diff)
	}
}
