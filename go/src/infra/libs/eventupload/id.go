// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"fmt"
	"log"
	"os"
	"sync/atomic"
	"time"

	"go.chromium.org/luci/common/clock"

	"golang.org/x/net/context"
)

var (
	// processIDPrefix is an InsertIDGenerator prefix that is derived from the
	// current process parameters.
	processIDPrefix string

	// globalIDCounter is the default InsertIDGenerator Counter. It will increment
	// each time a new InsertIDGenerator is instantiated.
	globalIDCounter int64

	// globalIDGenerator is a process-global insert ID generator.
	globalIDGenerator InsertIDGenerator
)

func init() {
	// Derive processIDPrefix.
	h, err := os.Hostname()
	if err != nil {
		// Log to STDERR.
		log.Printf("eventupload: ERROR: os.Hostname(): %s", err)
		h = "UNKNOWN"
	}
	processIDPrefix = fmt.Sprintf("%s:%d:%d", h, os.Getpid(), time.Now().UnixNano())
}

// InsertIDGenerator generates unique Insert IDs.
//
// A zero-value InsertIDGenerator will populate itself from system and global
// parameters.
//
// InsertIDGenerator is safe for concurrent use.
type InsertIDGenerator struct {
	// Prefix is the string to append to the beginning of generated IDs. It should
	// be able to uniquely identify this specific process, such that in-process
	// counting can reliably generate unique IDs.
	//
	// If empty, a process-derived unique prefix will be used.
	Prefix string

	// Counter is a pointer to an atomically-managed counter. It is applied to
	// differentiate Insert IDs produced by the same InsertIDGenerator instance.
	//
	// For a given Prefix, a Counter may never generate the same value.
	//
	// If nil, a global counter will be used.
	Counter *int64
}

// Generate generates a unique Insert ID.
func (gen *InsertIDGenerator) Generate(c context.Context) string {
	prefix, counter := gen.Prefix, gen.Counter
	if prefix == "" {
		prefix = processIDPrefix
	}
	if counter == nil {
		counter = &globalIDCounter
	}

	now := clock.Now(c)
	return fmt.Sprintf("%s:%d:%d", prefix, now.UnixNano(), atomic.AddInt64(counter, 1))
}
