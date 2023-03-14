// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"bytes"
	"context"
	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"os"
	"path/filepath"
	"sync"

	log "github.com/golang/glog"
)

// logging labels's key.
const (
	logLabelKeyID        = "id"
	logLabelKeyBacktrace = "backtrace"
)

var experiments Experiments

// Builder is a builder.
type Builder struct {
	// path system used in the build.
	path   *Path
	hashFS *hashfs.HashFS

	// arg table to intern command line args of steps.
	argTab symtab

	envmu sync.Mutex
	// envfile content cache for `ninja -t msvc -e envfile ..`
	envfiles map[string][]string

	stepDefs StepDefs

	reCacheEnableRead  bool
	reCacheEnableWrite bool

	actionSalt []byte

	sharedDepsLog SharedDepsLog
}

// Metadata is a metadata of the build process.
type Metadata struct {
	// KV is an arbitrary key-value pair in the metadata.
	KV     map[string]string
	NumCPU int
	GOOS   string
	GOARCH string
}

func (b *Builder) envfile(ctx context.Context, fname string) []string {
	b.envmu.Lock()
	defer b.envmu.Unlock()
	envs, ok := b.envfiles[fname]
	if ok {
		return envs
	}
	if log.V(1) {
		clog.Infof(ctx, "load envfile:%s", fname)
	}
	// TODO(b/266518906): use b.hashFS.ReadFile
	buf, err := os.ReadFile(filepath.Join(b.path.ExecRoot, fname))
	if err != nil {
		clog.Warningf(ctx, "failed to load envfile:%s: %v", fname, err)
		return nil
	}
	for len(buf) > 0 {
		i := bytes.IndexByte(buf, '\000')
		if i < 0 {
			envs = append(envs, string(buf))
			break
		}
		e := string(buf[:i])
		buf = buf[i+1:]
		if e != "" {
			envs = append(envs, e)
		}
	}
	b.envfiles[fname] = envs
	return envs
}
