// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package execute runs commands.
package execute

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"time"

	"infra/build/siso/hashfs"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/reapi/merkletree"
	"infra/build/siso/toolsupport/shutil"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
)

// Executor is an interface to run the cmd.
type Executor interface {
	Run(ctx context.Context, cmd *Cmd) error
}

// Cmd includes all the information required to run a build command.
type Cmd struct {
	// ID is an unique id of the cmd.
	ID string

	// Desc is a description of the cmd.
	Desc string

	// ActionName is an action name of the cmd.
	ActionName string

	// Args holds command line arguments.
	Args []string

	// Env specifies the environment of the process.
	Env []string

	// RSPFile is a filename of rsp file for the cmd.
	RSPFile string

	// RSPFileContent is a content of rsp file for the cmd.
	RSPFileContent []byte

	// CmdHash is a hash of the command line.
	CmdHash []byte

	// ExecRoot is a exec root directory of the cmd.
	ExecRoot string

	// Dir specifies the working direcotry of the cmd,
	// relative to ExecRoot.
	Dir string

	// Inputs are input files of the cmd,
	// relative to ExecRoot.
	Inputs []string // may be overridden by deps inputs.

	// ToolInputs are tool input files of the cmd,
	// relative to ExecRoot.
	ToolInputs []string // added to deps inputs.

	// Outputs are output files of the cmd,
	// relative to ExecRoot.
	Outputs []string

	// If UseSystemInputs is true, inputs may include system includes,
	// but it won't be included in remote exec request unless those files
	// exist in the platform container image.
	UseSystemInput bool

	// Deps specifies deps type of the cmd, "gcc", "msvc".
	Deps string

	// Depfile specifies a filename for dep info, relative to ExecRoot.
	Depfile string

	// DepsArgs are args to get deps.
	// if empty, it will be generated from Args + Deps.
	DepsArgs []string

	// If Restat is true
	// - output files may be used only for inputs
	// - no need to update mtime if content is not changed.
	Restat bool

	// Pure indicates the cmd is pure command, analogue to pure function.
	// i.e. inputs/outputs is fully specified, and
	// won't access other files during execution.
	// It implies it could be safely cacheable, and remote executable.
	Pure bool

	// HashFS is a hash fs that the cmd runs on.
	HashFS *hashfs.HashFS

	// Platform is a platform properties for remote execution.
	Platform map[string]string

	// RemoteWrapper is a wrapper command when the cmd runs on remote execution backend.
	RemoteWrapper string

	// RemoteCommand is a argv[0] when the cmd runs on remote execution backend, if not empty.
	// e.g. "python3".
	RemoteCommand string

	// RemoteInputs specifies substitute files for remote execution.
	// key is filename used in remote exec inputs.
	// value is filename on local disk.
	// relative to ExecRoot.
	RemoteInputs map[string]string

	// CanonicalizeDir specifies remote execution will canonicalize
	// working directory or not.
	CanonicalizeDir bool

	// DoNotCache specifies it won't update cache in remote execution.
	DoNotCache bool

	// SkipCacheLookup specifies it won't lookup cache in remote execution.
	SkipCacheLookup bool

	// Timeout specifies timeout of the cmd.
	Timeout time.Duration

	// ActionSalt is arbitrary bytes used for cache salt.
	ActionSalt []byte

	// FileTrace is a FileTrace info if enabled.
	FileTrace *FileTrace

	stdoutWriter, stderrWriter io.Writer
	stdoutBuffer, stderrBuffer bytes.Buffer

	actionDigest digest.Digest
	actionResult *rpb.ActionResult
}

// FileTrace is a file trace of the cmd.
// Path is relative to ExecRoot of the cmd.
type FileTrace struct {
	Inputs  []string
	Outputs []string
}

// String returns an ID of the cmd.
func (c *Cmd) String() string {
	return c.ID
}

// Command returns a command line string.
func (c *Cmd) Command() string {
	if len(c.Args) == 3 && c.Args[0] == "/bin/sh" && c.Args[1] == "-c" {
		return c.Args[2]
	}
	return shutil.Join(c.Args)
}

// AllInputs returns all inputs of the cmd.
func (c *Cmd) AllInputs() []string {
	if c.RSPFile == "" {
		return c.Inputs
	}
	inputs := make([]string, len(c.Inputs)+1)
	copy(inputs, c.Inputs)
	inputs[len(inputs)-1] = c.RSPFile
	return inputs
}

// AllOutputs returns all outputs of the cmd.
func (c *Cmd) AllOutputs() []string {
	if c.Depfile == "" {
		return c.Outputs
	}
	outputs := make([]string, len(c.Outputs)+1)
	copy(outputs, c.Outputs)
	outputs[len(outputs)-1] = c.Depfile
	return outputs
}

// SetStdoutWriter sets w for stdout.
func (c *Cmd) SetStdoutWriter(w io.Writer) {
	c.stdoutWriter = w
}

// SetStderrWriter sets w for stderr.
func (c *Cmd) SetStderrWriter(w io.Writer) {
	c.stderrWriter = w
}

// StdoutWriter returns a writer set for stdout.
func (c *Cmd) StdoutWriter() io.Writer {
	c.stdoutBuffer.Reset()
	if c.stdoutWriter == nil {
		return &c.stdoutBuffer
	}
	return io.MultiWriter(c.stdoutWriter, &c.stdoutBuffer)
}

// StderrWriter returns a writer set for stderr.
func (c *Cmd) StderrWriter() io.Writer {
	c.stderrBuffer.Reset()
	if c.stderrWriter == nil {
		return &c.stderrBuffer
	}
	return io.MultiWriter(c.stderrWriter, &c.stderrBuffer)
}

// Stdout returns stdout output of the cmd.
func (c *Cmd) Stdout() []byte {
	return c.stdoutBuffer.Bytes()
}

// Stderr returns stderr output of the cmd.
// XXX: remote-apis merges stderr into stdout.
func (c *Cmd) Stderr() []byte {
	return c.stderrBuffer.Bytes()
}

// ActionDigest returns action digest of the cmd.
func (c *Cmd) ActionDigest() digest.Digest {
	return c.actionDigest
}

// Digest computes action digest of the cmd.
// If ds is nil, then it will reuse the previous calculated digest if any.
func (c *Cmd) Digest(ctx context.Context, ds *digest.Store) (digest.Digest, error) {
	// TODO(jwata): implement this method.
	return digest.Digest{}, nil
}

// SetActionResults sets action result to the cmd.
func (c *Cmd) SetActionResult(result *rpb.ActionResult) {
	c.actionResult = result
}

// ActionResult returns the action result of the cmd.
func (c *Cmd) ActionResult() *rpb.ActionResult {
	return c.actionResult
}

// EntriesFromResult returns output file entries for the cmd and result.
func (c *Cmd) EntriesFromResult(ctx context.Context, ds hashfs.DataSource, result *rpb.ActionResult) []merkletree.Entry {
	var entries []merkletree.Entry
	for _, f := range result.GetOutputFiles() {
		if f.Digest == nil {
			continue
		}
		fname := filepath.Join(c.Dir, f.Path)
		entries = append(entries, merkletree.Entry{
			Name:         fname,
			Data:         ds.DigestData(digest.FromProto(f.Digest), fname),
			IsExecutable: f.IsExecutable,
		})
	}
	for _, s := range result.GetOutputSymlinks() {
		if s.Target == "" {
			continue
		}
		fname := filepath.Join(c.Dir, s.Path)
		entries = append(entries, merkletree.Entry{
			Name:   fname,
			Target: s.Target,
		})
	}
	for _, d := range result.GetOutputDirectories() {
		// XXX: assume execute/remoteexec processResult expands to files
		dname := filepath.Join(c.Dir, d.Path)
		entries = append(entries, merkletree.Entry{
			Name: dname,
		})
	}
	return entries
}
