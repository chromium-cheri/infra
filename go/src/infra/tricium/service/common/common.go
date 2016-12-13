// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package common implements common functionality for the Tricium service modules.
package common

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/context"

	"google.golang.org/appengine/log"
)

// Entity encapsulates a byte slice for storing in datastore.
type Entity struct {
	Value []byte
}

// ServiceRequest lists information needed to make an analysis request to the service.
// This struct lists the expected fields of an entry in the service queue.
type ServiceRequest struct {
	// The name of the project connected to Tricium.
	Project string `url:"project"`
	// The Git ref to use in the Git repo connected to the project.
	GitRef string `url:"git-ref"`
	// Paths to files to analyze (from the repo root).
	Files []string `url:"files,"`
}

// ParseServiceRequest creates and populates a ServiceRequest struct from URL values.
// An error is raised if one or more values are missing.
func ParseServiceRequest(v url.Values) (*ServiceRequest, error) {
	res := &ServiceRequest{}
	res.Project = v.Get("project")
	res.GitRef = v.Get("git-ref")
	res.Files = strings.Split(v.Get("files"), ",")
	if res.Project == "" || res.GitRef == "" || len(res.Files) == 0 {
		return nil, fmt.Errorf("failed to parse service request, missing values: %v", res)
	}
	return res, nil
}

// LaunchRequest lists information needed to launch a workflow for a run.
// A run correspond to one instance of a request.
type LaunchRequest struct {
	// The ID of this run.
	RunID int64 `url:"run-id"`
	// The name of the project connected to Tricium.
	Project string `url:"project"`
	// The Git ref to use in the Git repo connected to the project.
	GitRef string `url:"git-ref"`
	// Paths to files to analyze (from the repo root).
	Files []string `url:"files,"`
	// URL to the Git repo connected to this project.
	GitRepo string `url:"git-repo"`
}

// ParseLaunchRequest creates and populates a LaunchRequest struct from URL values.
// An error is raised if one or more values are missing.
func ParseLaunchRequest(v url.Values) (*LaunchRequest, error) {
	fmt.Printf("Converting URL values to launch request: %v", v)
	res := &LaunchRequest{}
	runID := v.Get("run-id")
	res.Project = v.Get("project")
	res.GitRepo = v.Get("git-repo")
	res.GitRef = v.Get("git-ref")
	res.Files = strings.Split(v.Get("files"), ",")
	if runID == "" || res.Project == "" || res.GitRepo == "" ||
		res.GitRef == "" || len(res.Files) == 0 {
		return nil, fmt.Errorf("failed to parse launch request, missing values: %s, %v", runID, res)
	}
	r, err := strconv.Atoi(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse launcher request, failed to convert run ID")
	}
	res.RunID = int64(r)
	return res, nil
}

// DriverRequest lists information needed to launch a worker and driver the
// workflow from that worker.
type DriverRequest struct {
	// The kind of driver request; trigger, collect.
	Kind DriverRequestKind `url:"kind"`
	// The ID of this run.
	RunID int64 `url:"run-id"`
	// The hash to the isolated input with Tricium data needed by this worker.
	IsolatedInput string `url:"isolated-input"`
	// The name of the worker to launch a swarming task for.
	Worker string `url:"worker"`
}

// DriverRequestKind specifies the kind of driver request, trigger or collect.
type DriverRequestKind uint8

const (
	// TRIGGER is for driver requests that should trigger a swarming task for a worker.
	TRIGGER DriverRequestKind = iota + 1
	// COLLECT is for driver requests that should collect results for a worker.
	COLLECT
)

// ParseDriverRequest creates and populates a DriverRequest struct from URL values.
// An error is raised if one or more values are missing.
func ParseDriverRequest(v url.Values) (*DriverRequest, error) {
	res := &DriverRequest{}
	kind := v.Get("kind")
	runID := v.Get("run-id")
	res.IsolatedInput = v.Get("isolated-input")
	res.Worker = v.Get("worker")
	if kind == "" || runID == "" || res.IsolatedInput == "" || res.Worker == "" {
		return nil, fmt.Errorf("failed to parse driver request, missing values: %s, %s, %v", kind, runID, res)
	}
	r, err := strconv.Atoi(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse driver request, failed to convert run ID")
	}
	res.RunID = int64(r)
	k, err := strconv.Atoi(kind)
	if err != nil {
		return nil, fmt.Errorf("failed to parse driver request, failed to convert request kind")
	}
	res.Kind = DriverRequestKind(k)
	return res, nil
}

// ReporterRequest lists information needed to report progress for a request,
// workflow, or worker.
type ReporterRequest struct {
	// The kind of reporter request.
	Kind ReporterRequestKind `url:"kind"`
	// The ID of this run.
	RunID int64 `url:"run-id"`
	// The name of the project connected to Tricium.
	// Included in 'request-received'.
	Project string `url:"project,omitempty"`
	// The Git ref to use in the Git repo connected to the project.
	// Included in 'request-received'.
	GitRef string `url:"git-ref,omitempty"`
	// Paths to files to analyze (from the repo root).
	// Included in 'request-received'.
	Files []string `url:"files,omitempty"`
	// URL to the Git repo connected to this project.
	// Included in 'request-received'.
	GitRepo string `url:"git-repo,omitempty"`
	// The hash to the isolated input with Tricium data needed by the named worker.
	// Included in 'worker-launched'.
	IsolatedInput string `url:"isolated-input,omitempty"`
	// The name of the worker.
	// Included in 'worker-launched' and 'worker-done'.
	Worker string `url:"worker,omitempty"`
	// URL to the task launched for a worker.
	// Included in 'worker-launched'.
	TaskURL string `url:"task-url,omitempty"`
	// The hash to the isolated output, with Tricium data, provided by the named worker.
	// Included in 'worker-done'.
	IsolatedOutput string `url:"isolated-output,omitempty"`
	// The exit code of the worker.
	// Included in 'worker-done'.
	ExitCode int `url:"exit-code,omitempty"`
}

// ReporterRequestKind specifies the kind of reporter request.
type ReporterRequestKind uint8

const (
	// WorkflowLaunched is for when a workflow has been launched by the launcher.
	WorkflowLaunched = iota + 1
	// WorkerLaunched is for when a worker has been launched by the driver.
	WorkerLaunched
	// WorkerDone is for when a worker is done and results have been collected.
	WorkerDone
)

// ParseReporterRequest creates and populates a ReporterRequest struct from URL values.
// An error is raised if one or more values are missing. Required values vary depending on
// request kind.
func ParseReporterRequest(v url.Values) (*ReporterRequest, error) {
	res := &ReporterRequest{}
	kind := v.Get("kind")
	runID := v.Get("run-id")
	if kind == "" || runID == "" {
		return nil, fmt.Errorf("failed to parse reporter request, missing values: %s, %s", runID, kind)
	}
	r, err := strconv.Atoi(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse reporter request, failed to convert run ID")
	}
	res.RunID = int64(r)
	k, err := strconv.Atoi(kind)
	if err != nil {
		return nil, fmt.Errorf("failed to parse reporter request, failed to convert request kind")
	}
	res.Kind = ReporterRequestKind(k)
	if res.Kind == WorkerLaunched {
		res.Worker = v.Get("worker")
		res.IsolatedInput = v.Get("isolated-input")
		res.TaskURL = v.Get("task-url")
		if res.Worker == "" || res.IsolatedInput == "" || res.TaskURL == "" {
			return nil, fmt.Errorf("failed to parse reporter request, missing values for kind worker-launched")
		}
	}
	if res.Kind == WorkerDone {
		res.Worker = v.Get("worker")
		res.IsolatedOutput = v.Get("isolated-output")
		exitCode := v.Get("exit-code")
		if res.Worker == "" || res.IsolatedOutput == "" || exitCode == "" {
			return nil, fmt.Errorf("failed to parse reporter request, missing values for kind worker-done")
		}
		res.ExitCode, err = strconv.Atoi(exitCode)
		if err != nil {
			return nil, fmt.Errorf("failed to parse reporter request, failed to convert exit code")
		}
	}
	return res, nil
}

// ShowBasePage executes the base page template.
// This is the service landing page showing navigation links, a form for
// Gerrit analysis requests, and a status message (provided as an argument).
func ShowBasePage(ctx context.Context, w http.ResponseWriter, m string) {
	u := map[string]interface{}{
		"StatusMsg": m,
	}
	t := template.Must(template.ParseFiles("templates/base.html"))
	if err := t.Execute(w, u); err != nil {
		ReportServerError(ctx, w, err)
	}
}

// ReportServerError reports back a server error (http code 500).
func ReportServerError(ctx context.Context, w http.ResponseWriter, err error) {
	log.Errorf(ctx, "Error: %v", err)
	http.Error(w, "An internal server error occured. We are working on it ;)",
		http.StatusInternalServerError)
}
