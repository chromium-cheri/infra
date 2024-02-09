// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjaquery

// go/reqs-for-peep
// TODO: use protobuf

type IDEAnalysis struct {
	BuildArtifactRoot string       `json:"build_artifact_root"`
	Sources           []sourceFile `json:"sources"`
	Status            status       `json:"status"`
}

type sourceFile struct {
	Path              string          `json:"path"`
	WorkingDir        string          `json:"working_dir"`
	CompilerArguments []string        `json:"compiler_arguments"`
	Generated         []generatedFile `json:"generated,omitempty"`
	Deps              []string        `json:"deps,omitempty"`
	Status            status          `json:"status"`
}

type generatedFile struct {
	Path     string `json:"path"`
	Contents string `json:"contents,omitempty"` // []byte?
}

type code string

const (
	Ok      code = "OK"
	Failure code = "FAILURE"
)

type status struct {
	Code    code   `json:"code"`
	Message string `json:"message,omitempty"`
}
