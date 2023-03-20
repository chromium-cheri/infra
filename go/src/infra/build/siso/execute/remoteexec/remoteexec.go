// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package remoexec executes cmd with remote exec API.
package remoteexec

import (
	"context"
	"errors"
	"runtime"

	"infra/build/siso/execute"
	"infra/build/siso/reapi"
	"infra/build/siso/sync/semaphore"
)

// to protect from OOM.
var Semaphore = semaphore.New("remoteexec-digest", runtime.NumCPU()*10)

// RemoteExec is executor with remote exec API.
type RemoteExec struct {
	client *reapi.Client
}

// New creates new remote executor.
func New(ctx context.Context, client *reapi.Client) *RemoteExec {
	return &RemoteExec{
		client: client,
	}
}

// Run runs a cmd.
func (re *RemoteExec) Run(ctx context.Context, cmd *execute.Cmd) error {
	// TODO(b/266518906): migrate from infra_internal/experimental
	return errors.New("not implemented")
}
