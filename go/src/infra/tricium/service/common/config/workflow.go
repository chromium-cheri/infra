// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config implements shared config functionality for the Tricium service modules.
package config

// TriciumData specifies data needed or provided by Tricium analyzers/workers.
type TriciumData string

const (
	GitFileDetails   TriciumData = "git_file_details"
	Files            TriciumData = "files"
	ClangDetails     TriciumData = "clang_details"
	Results_Comments TriciumData = "results_comments"
)

// Workflow is a specification of a Tricium workflow.
type Workflow struct {
	Workers []Worker `json:"worker"`
}

// Worker is a specification of a Tricium worker.
type Worker struct {
	Name         string        `json:"name"`
	Needs        TriciumData   `json:"needs"`
	Provides     TriciumData   `json:"provides"`
	Next         []string      `json:"next"`
	Dimensions   []string      `json:"dimentions"`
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
