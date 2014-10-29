// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"code.google.com/p/go-uuid/uuid"
	"infra/logdog/types"
)

// Environment variable names
const (
	// The overarching Butler session name. This is set by a parent Butler process when it is configured
	// to launch a child process. The child can use this environment variable to identify the Session name.
	// The Butler can also use this value to infer the session name if one isn't supplied.
	EnvSessionName = "BUTLER_SESSION_NAME"
	// The path to the Butler's stream server endpoint. This can be used by subsequent Butler instances or
	// applications to initiate a new Butler stream with an existing Butler stream server process. If
	// a subprocess is launched with a stream server configuration, it will propagate this path to its
	// child processes.
	EnvStreamServerPath = "BUTLER_STREAM_SERVER_PATH"
)

// An enviornment variable entry.
type EnvironEntry struct {
	Key   string
	Value string
}

// A slice of environment variable entries.
type EnvironSlice []EnvironEntry

// Generates a new, random session ID.
func GenerateSessionName() types.SessionName {
	return types.SessionName(uuid.NewUUID().String())
}

// Returns a sorted slice of EnvironEntry objects pulled from the current envrionemnt.
func getSortedEnviron() EnvironSlice {
	environ := os.Environ()

	// Split 'env' into a map
	environList := make(EnvironSlice, len(environ))
	for idx, entry := range os.Environ() {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) == 0 {
			continue
		}

		entry := EnvironEntry{Key: parts[0]}
		if len(parts) == 2 {
			entry.Value = parts[1]
		}
		environList[idx] = entry
	}
	sort.Sort(environList)
	return environList
}

//
// EnvironSlice
//

// Implements sort.Interface.Len
func (e EnvironSlice) Len() int {
	return len(e)
}

// Implements sort.Interface.Less
func (e EnvironSlice) Less(i, j int) bool {
	return (e[i].Key < e[j].Key)
}

// Implements sort.Interface.Swap
func (e EnvironSlice) Swap(i, j int) {
	e[i], e[j] = e[j], e[i]
}

//
// EnvironEntry
//

// Converts an 'EnvironEntry' to a string for 'fmt'.
func (e *EnvironEntry) String() string {
	return fmt.Sprintf("%s=%s", e.Key, e.Value)
}
