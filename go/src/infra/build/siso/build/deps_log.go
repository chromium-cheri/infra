// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"errors"
	"sync"
	"time"
)

// DepsLog is an interface to access deps log.
type DepsLog interface {
	// Get gets the dependencies and the last modified time by an output with cmdhash.
	// An error is returned when the deps log is not found.
	Get(ctx context.Context, output string, cmdhash []byte) (deps []string, mtime time.Time, err error)

	// Records records the dependencies with the last modified time for an output with cmdhash.
	Record(ctx context.Context, output string, cmdhash []byte, mtime time.Time, deps []string) (updaetd bool, err error)
}

// DepsLogs combines local deps log and shared deps log.
type DepsLogs struct {
	Local  DepsLog
	Shared DepsLog
}

// Get returns a local deps log if available. Otherwise, gets a shared deps log.
func (d DepsLogs) Get(ctx context.Context, output string, cmdhash []byte) ([]string, time.Time, error) {
	deps, t, err := d.Local.Get(ctx, output, cmdhash)
	if err == nil {
		return deps, t, nil
	}
	if d.Shared == nil {
		return nil, time.Time{}, errors.New("not found")
	}
	return d.Shared.Get(ctx, output, cmdhash)
}

// Record records the deps log to both local and shared locations.
func (d DepsLogs) Record(ctx context.Context, output string, cmdhash []byte, t time.Time, deps []string) (bool, error) {
	var wg sync.WaitGroup
	wg.Add(1)
	// updated flags
	var lu, su bool
	var lerr, serr error
	go func() {
		defer wg.Done()
		lu, lerr = d.Local.Record(ctx, output, cmdhash, t, deps)
	}()
	if d.Shared != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lu, serr = d.Shared.Record(ctx, output, cmdhash, t, deps)
		}()
	}
	wg.Wait()
	updated := lu || su
	if lerr != nil {
		return updated, lerr
	}
	if serr != nil {
		return updated, serr
	}
	return updated, nil
}
