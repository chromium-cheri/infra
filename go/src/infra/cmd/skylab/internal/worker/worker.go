// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package worker implements a constructor for skylab_swarming_worker
// commands.
package worker

import (
	"fmt"

	"github.com/google/uuid"

	"infra/cmd/skylab/internal/site"
)

// DefaultPath is the default path for skylab_swarming_worker.
const DefaultPath = "/opt/infra-tools/skylab_swarming_worker"

// Command is a constructor for skylab_swarming_worker commands.
type Command struct {
	// Path to skylab_swarming_worker.  The default is DefaultPath.
	Path string

	// TaskName is required.
	TaskName string
	// LogdogAnnotationURL can be set automatically with Env.
	LogdogAnnotationURL string
	// AdminService can be set automatically with Env.
	AdminService string

	// makeUUID is for testing.
	makeUUID func() string
}

// Finalize finalizes the command, filling in any defaults as needed,
// and returns the args for running the command.  This method is
// idempotent.
func (c *Command) Finalize(o ...Option) []string {
	if c.Path == "" {
		c.Path = DefaultPath
	}
	if c.makeUUID == nil {
		c.makeUUID = newUUID
	}
	for _, o := range o {
		o(c)
	}
	args := []string{c.Path}
	if c.TaskName != "" {
		args = append(args, "-task-name", c.TaskName)
	}
	if c.LogdogAnnotationURL != "" {
		args = append(args, "-logdog-annotation-url", c.LogdogAnnotationURL)
	}
	if c.AdminService != "" {
		args = append(args, "-admin-service", c.AdminService)
	}
	return args
}

// Option is passed to Finalize to help construct the command.
type Option func(*Command)

// Env is an Option for configuring environment dependent options in Finalize.
func Env(e site.Environment) Option {
	return func(c *Command) {
		if c.LogdogAnnotationURL == "" {
			u := logdogURL{
				Host:    e.LogDogHost,
				Project: e.LUCIProject,
				Prefix:  "skylab/" + c.makeUUID(),
			}
			c.LogdogAnnotationURL = u.String()
		}
		if c.AdminService == "" {
			c.AdminService = e.AdminService
		}
	}
}

func newUUID() string {
	return uuid.New().String()
}

// staticUUID is an Option which sets a dummy UUID function that
// returns the given string.
func staticUUID(u string) Option {
	return func(c *Command) {
		c.makeUUID = func() string { return u }
	}
}

// logdogURL is a constructor for LogDog annotation URLs.
type logdogURL struct {
	Host    string
	Project string
	Prefix  string
}

func (u logdogURL) String() string {
	return fmt.Sprintf("logdog://%s/%s/%s/+/annotations", u.Host, u.Project, u.Prefix)
}
