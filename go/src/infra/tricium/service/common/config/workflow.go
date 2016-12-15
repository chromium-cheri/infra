// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config implements shared config functionality for the Tricium service modules.
package config

// TriciumData specifies data needed or provided by Tricium analyzers/workers.
type TriciumData string

const (
	// GitFileDetails specifies details needed to access files from a Git repo,
	// including which files to access.
	GitFileDetails TriciumData = "git_file_details"
	// Files specifies which files to analyze. Listed files can be assumed to be
	// isolated and available during execution.
	Files TriciumData = "files"
	// ClangDetails specifies details needed to replay a clang compilation.
	// Files listed as needed for the compilation can be asssumed to be isolated
	// and available during execution.
	ClangDetails TriciumData = "clang_details"
	// ResultsComments specifies results as comments.
	ResultsComments TriciumData = "results_comments"
)

// Workflow is a specification of a Tricium workflow.
type Workflow struct {
	WorkerTopic    string   `json:"worker-topic"`
	ServiceAccount string   `json:"service-account"`
	Workers        []Worker `json:"worker"`
}

// Worker is a specification of a Tricium worker.
type Worker struct {
	Name         string        `json:"name"`
	Needs        TriciumData   `json:"needs"`
	Provides     TriciumData   `json:"provides"`
	Next         []string      `json:"next"`
	Platform     string        `json:"platform"`
	Dimensions   []string      `json:"dimensions"`
	CipdPackages []CipdPackage `json:"cipd-packages"`
	Cmd          Cmd           `json:"cmd"`
	Deadline     uint8         `json:"deadline"`
}

// CipdPackage specifies a CIPD package.
type CipdPackage struct {
	PackageName string `json:"package-name"`
	Path        string `json:"path"`
	Version     string `json:"version"`
}

// Cmd specifies a command, as an executable with arguments.
type Cmd struct {
	Exec string   `json:"exec"`
	Args []string `json:"args"`
}
