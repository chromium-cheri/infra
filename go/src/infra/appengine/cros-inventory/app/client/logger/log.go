// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import (
	"time"
)

// LogEntry represents log entry.
type LogEntry struct {
	Timestamp time.Time
	Message   string
}

// Log the LogEntry based on input.
func Log(s string) LogEntry {
	return LogEntry{
		Message:   s,
		Timestamp: time.Now().UTC(),
	}
}

// Merge multiple LogEntry.
func Merge(ls [][]LogEntry) []LogEntry {
	entryLen := 0
	for _, l := range ls {
		entryLen = entryLen + len(l)
	}
	allEntries := make([]LogEntry, 0, entryLen)
	for _, l := range ls {
		for _, e := range l {
			allEntries = append(allEntries, e)
		}
	}
	return allEntries
}
