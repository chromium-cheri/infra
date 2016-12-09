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
	"time"

	"golang.org/x/net/context"

	"google.golang.org/appengine/log"
)

// ServiceRequest lists information needed to make an analysis request to the service.
// This struct lists the expected fields of an entry in the service queue.
type ServiceRequest struct {
	// The name of the project connected to Tricium.
	Project string `url:"project"`
	// The Git ref to use in the Git repo connected to the project.
	GitRef string `url:"git-ref"`
	// Paths to files to analyze (from the repo root).
	Files []string `url:",files"`
}

// ParseServiceRequest creates and populates a ServiceRequest struct from URL values.
// An error is raised if one or more values are missing.
func ParseServiceRequest(v url.Values) (*ServiceRequest, error) {
	res := &ServiceRequest{}
	res.Project = v.Get("project")
	res.GitRef = v.Get("git-ref")
	res.Files = strings.Split(v.Get("files"), ",")
	if res.Project == "" || res.GitRef == "" || len(res.Files) == 0 {
		return nil, fmt.Errorf("failed to parse service request, missing values")
	}
	return res, nil
}

// LaunchRequest lists information needed to launch a workflow for a run.
// A run correspond to one instance of a request.
type LaunchRequest struct {
	// The ID of this run.
	RunID string `url:"run-id"`
	// The name of the project connected to Tricium.
	Project string `url:"project"`
	// The Git ref to use in the Git repo connected to the project.
	GitRef string `url:"git-ref"`
	// Paths to files to analyze (from the repo root).
	Files []string `url:",files"`
	// URL to the Git repo connected to this project.
	GitRepo string `url:"git-repo"`
}

// ParseLaunchRequest creates and populates a LaunchRequest struct from URL values.
// An error is raised if one or more values are missing.
func ParseLaunchRequest(v url.Values) (*LaunchRequest, error) {
	res := &LaunchRequest{}
	res.RunID = v.Get("run-id")
	res.Project = v.Get("project")
	res.GitRepo = v.Get("git-repo")
	res.GitRef = v.Get("git-ref")
	res.Files = strings.Split(v.Get("files"), ",")
	if res.RunID == "" || res.Project == "" || res.GitRepo == "" ||
		res.GitRef == "" || len(res.Files) == 0 {
		return nil, fmt.Errorf("failed to parse launch request, missing values")
	}
	return res, nil
}

// DriverRequest lists information needed to launch a worker and driver the
// workflow from that worker.
type DriverRequest struct {
	// The kind of driver request; trigger, collect.
	Kind DriverRequestKind `url:"kind"`
	// The ID of this run.
	RunID string `url:"run-id"`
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
	res.RunID = v.Get("run-id")
	res.IsolatedInput = v.Get("isolated-input")
	res.Worker = v.Get("worker")
	if kind == "" || res.RunID == "" || res.IsolatedInput == "" || res.Worker == "" {
		return nil, fmt.Errorf("failed to parse driver request, missing values")
	}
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
	RunID string `url:"run-id"`
	// The name of the project connected to Tricium.
	// Included in 'request-received'.
	Project string `url:"project,omitempty"`
	// The Git ref to use in the Git repo connected to the project.
	// Included in 'request-received'.
	GitRef string `url:"git-ref,omitempty"`
	// Paths to files to analyze (from the repo root).
	// Included in 'request-received'.
	Files []string `url:",files,omitempty"`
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
	// RequestReceived is for when a request has been received by the service.
	RequestReceived ReporterRequestKind = iota + 1
	// WorkflowLaunched is for when a workflow has been launched by the launcher.
	WorkflowLaunched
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
	res.RunID = v.Get("run-id")
	if kind == "" || res.RunID == "" {
		return nil, fmt.Errorf("failed to parse reporter request, missing values")
	}
	k, err := strconv.Atoi(kind)
	if err != nil {
		return nil, fmt.Errorf("failed to parse reporter request, failed to convert request kind")
	}
	res.Kind = ReporterRequestKind(k)
	if res.Kind == RequestReceived {
		res.Project = v.Get("project")
		res.GitRepo = v.Get("git-repo")
		res.GitRef = v.Get("git-ref")
		res.Files = strings.Split(v.Get("files"), ",")
		if res.Project == "" || res.GitRepo == "" || res.GitRef == "" || len(res.Files) == 0 {
			return nil, fmt.Errorf("failed to parse reporter request, missing values for kind request-received")
		}
	}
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

// Run tracks the processing of one analysis request.
// Stored under the 'Run' entity in datastore.
type Run struct {
	// Unique ID for this run.
	ID string
	// The time when the corresponding request was received, time recorded in the reporter.
	Received time.Time
	// State of this run; received, launched, or done-*, with done indicating success.
	State RunState
	// The Tricium connected project receiving the request.
	Project string
	// The file paths listed in the request.
	Files []string
	// Git repository hosting files in the request.
	GitRepo string
	// Git ref to use in the Git repo.
	GitRef string
}

// RunState specifies the state of a run, analyzer, or worker.
type RunState uint8

const (
	// Received is for when an analysis request has been received.
	Received RunState = iota + 1
	// Launched is for when the workflow of a request has been launched.
	Launched
	// DoneSuccess is for when a workflow, analyzer, or worker has successfully completed.
	DoneSuccess
	// DoneFailure is for when a workflow, analyzer, or worker has completed with failure.
	// For an analyzer or workflow, this state is aggregated from underlying worker or analyzers.
	// A worker is considered to have completed with failure if it has produced results, when
	// those results are comments.
	DoneFailure
	// DoneException is for when a workflow, analyzer, or worker has completed with an exception.
	// Any non-zero exit code of a worker is considered an exception.
	// For an analyzer or workflow, this state is aggregated from underying workers or analyzers.
	DoneException
)

// Analyzer tracks the execution of an analyzer. This may happen in one or more
// workers, each running on different platforms.
// Stored under the entity 'Analyzer' in datastore, with a 'Run' parent entity.
type Analyzer struct {
	// The name of the analyzer. The workflow for a run may have several
	// workers for one analyzer, each running on different platforms.
	Name string
	// The state of this analyzer run; launched, or done-*, with done indicating success.
	// This state is an aggregation of the run state of analyzer workers.
	State RunState
}

// Worker tracks the execution of a worker.
// Stored under the entity 'Worker' in datastore, with an 'Analyzer' parent entity.
type Worker struct {
	// The name of the worker. Same as that used in the workflow configuration.
	Name string
	// The state of this worker run; launched, or done-*, with done indicating success.
	State RunState
	// The name of the platform configuration used for the swarming task of this worker.
	Platform string
	// The isolated input provided to the corresponding swarming task.
	IsolatedInput string
	// The isolated output collected from the corresponding swarming task.
	IsolatedOutput string
	// The names of the succeeding workers of this worker in the workflow.
	Next []string
	//  The exit code of the corresponding swarming task.
	ExitCode int
	// The task URL of the corresponding swarming task.
	TaskURL string
}

// ShowResultsPage executes the results page template
func ShowResultsPage(ctx context.Context, w http.ResponseWriter, runs []Run) {
	data := map[string]interface{}{
		"Runs": runs,
	}
	executeTemplate(ctx, template.Must(template.ParseFiles("templates/results.html")), w, data)
}

// ShowBasePage executes the base page template.
// This is the service landing page showing navigation links, a form for
// Gerrit analysis requests, and a status message (provided as an argument).
func ShowBasePage(ctx context.Context, w http.ResponseWriter, m string) {
	u := map[string]interface{}{
		"StatusMsg": m,
	}
	executeTemplate(ctx, template.Must(template.ParseFiles("templates/base.html")), w, u)
}

func executeTemplate(ctx context.Context, t *template.Template, w http.ResponseWriter, d interface{}) {
	if err := t.Execute(w, d); err != nil {
		ReportServerError(ctx, w, err)
	}
}

// ReportServerError reports back a server error (http code 500).
func ReportServerError(ctx context.Context, w http.ResponseWriter, err error) {
	log.Errorf(ctx, "Error: %v", err)
	http.Error(w, "An internal server error occured. We are working on it ;)",
		http.StatusInternalServerError)
}
