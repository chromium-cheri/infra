// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package logger provides utils to log the device operations.
package logger

import (
	"fmt"
	"time"
)

// LogEntry represents log entry.
type LogEntry struct {
	Timestamp time.Time
	Message   string
}

// Log the LogEntry based on input.
func Log(s string, args ...interface{}) LogEntry {
	ss := fmt.Sprintf(s, args...)
	fmt.Println(ss)
	return LogEntry{
		Message:   fmt.Sprintf(s, args...),
		Timestamp: time.Now().UTC(),
	}
}
