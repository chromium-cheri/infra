// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package worker

import (
	"reflect"
	"regexp"
	"testing"
)

func TestCommand_Args_with_path(t *testing.T) {
	t.Parallel()
	c := Command{Path: "/tmp/skylab_swarming_worker", TaskName: "admin_repair"}
	got := c.Args()
	want := []string{"/tmp/skylab_swarming_worker", "-task-name", "admin_repair"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("c.Args() = %#v; want %#v", got, want)
	}
}

func TestCommand_Args_default_path(t *testing.T) {
	t.Parallel()
	c := Command{TaskName: "admin_repair"}
	got := c.Args()
	want := []string{DefaultPath, "-task-name", "admin_repair"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("c.Args() = %#v; want %#v", got, want)
	}
}

type basicEnv struct {
	luciProject string
	logDogHost  string
	logPrefix   string
}

func (e basicEnv) LUCIProject() string {
	return e.luciProject
}

func (e basicEnv) LogDogHost() string {
	return e.logDogHost
}

func (e basicEnv) LogPrefix() string {
	return e.logPrefix
}

func TestEnv(t *testing.T) {
	t.Parallel()
	const service = "sirius.appspot.com"
	e := basicEnv{
		logDogHost:  "luci-logdog.appspot.com",
		luciProject: "chromeos",
		logPrefix:   "skylab/",
	}
	var c Command
	c.Config(Env(e))
	regex := `^logdog://luci-logdog\.appspot\.com/chromeos/skylab/.*/\+/annotations$`
	if !regexp.MustCompile(regex).Match([]byte(c.LogDogAnnotationURL)) {
		t.Errorf("LogdogAnnotationURL = %#v; doesn't match regexp %#v", c.LogDogAnnotationURL, regex)
	}
}
