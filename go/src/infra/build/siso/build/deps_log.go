// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"sync"
	"time"

	"cloud.google.com/go/storage"
)

// SharedDepsLog is a shared deps log on cloud storage bucket.
type SharedDepsLog struct {
	Bucket *storage.BucketHandle
	// XXX: better to put product in object path?
	// or use different bucket per product?
}

type depsLogEntry struct {
	Deps []string `json:"deps"`
}

// Get gets deps for output with cmdhash.
func (d SharedDepsLog) Get(ctx context.Context, output string, cmdhash []byte) ([]string, time.Time, error) {
	if d.Bucket == nil {
		return nil, time.Time{}, errors.New("not found")
	}
	// TODO(b/267576561): add Cloud trace integration.
	// ctx, span := trace.NewSpan(ctx, "depslog-get")
	// defer span.Close(nil)
	obj := d.Bucket.Object(path.Join(filepath.ToSlash(output), hex.EncodeToString(cmdhash)))
	rd, err := obj.NewReader(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer rd.Close()
	buf, err := io.ReadAll(rd)
	var ent depsLogEntry
	err = json.Unmarshal(buf, &ent)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("unmarshal err %s: %w", obj.ObjectName(), err)
	}
	return ent.Deps, rd.Attrs.LastModified, nil
}

// Record records deps for output with cmdhash.
func (d SharedDepsLog) Record(ctx context.Context, output string, cmdhash []byte, t time.Time, deps []string) (bool, error) {
	if d.Bucket == nil {
		return false, nil
	}
	// TODO(b/267576561): add Cloud trace integration.
	// ctx, span := trace.NewSpan(ctx, "depslog-record")
	// defer span.Close(nil)
	ent := depsLogEntry{
		Deps: deps,
	}
	obj := d.Bucket.Object(path.Join(filepath.ToSlash(output), hex.EncodeToString(cmdhash)))
	buf, err := json.Marshal(ent)
	if err != nil {
		return false, fmt.Errorf("marshal %s: %w", obj.ObjectName(), err)
	}
	wr := obj.NewWriter(ctx)
	for len(buf) > 0 {
		n, err := wr.Write(buf)
		if err != nil {
			return false, fmt.Errorf("write %s: %w", obj.ObjectName(), err)
		}
		buf = buf[n:]
	}
	err = wr.Close()
	if err != nil {
		return false, fmt.Errorf("close %s: %w", obj.ObjectName(), err)
	}
	return true, nil
}

// DepsLog is an interface to access deps log.
type DepsLog interface {
	Get(context.Context, string, []byte) ([]string, time.Time, error)
	Record(context.Context, string, []byte, time.Time, []string) (bool, error)
}

// DepsLogs combines local deps log and shared deps log.
type DepsLogs struct {
	Local  DepsLog
	Shared DepsLog
}

// Get gets deps for output with cmdhash from local, and from shared if missed.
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

// Record records deps for output with cmdhash to local and shared.
func (d DepsLogs) Record(ctx context.Context, output string, cmdhash []byte, t time.Time, deps []string) (bool, error) {
	var wg sync.WaitGroup
	wg.Add(1)
	var lok, sok bool
	var lerr, serr error
	go func() {
		defer wg.Done()
		lok, lerr = d.Local.Record(ctx, output, cmdhash, t, deps)
	}()
	if d.Shared != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sok, serr = d.Shared.Record(ctx, output, cmdhash, t, deps)
		}()
	}
	wg.Wait()
	if lerr != nil {
		return lok, lerr
	}
	if serr != nil {
		return sok, serr
	}
	return lok || sok, nil
}
