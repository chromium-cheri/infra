// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flags

import (
	"fmt"
	"os"
	"strings"
)

// debugMode is a flag.Value that represents a set of debugging modes.
type debugMode struct {
	Stats       bool // print operation counts/timing info
	Explain     bool // explain what caused a command to execute
	KeepDepFile bool // don't delete depfiles after they're read by ninja
	KeepRsp     bool // don't delete @response files on success
	List        bool // lists modes
}

// Check returns true if the user asked to print the list of modes.
func (m *debugMode) Check() bool {
	if m.List {
		fmt.Fprint(os.Stderr, `debugging modes - not implemented yet:
  stats        print operation counts/timing info
  explain      explain what caused a command to execute
  keepdepfile  don't delete depfiles after they're read by ninja
  keeprsp      don't delete @response files on success
multiple modes can be enabled via -d FOO -d BAR
`)
		return true
	}
	if m.Stats {
		fmt.Fprintln(os.Stderr, "WARNING: `-d stats` is not implemented yet")
	}
	if m.Explain {
		fmt.Fprintln(os.Stderr, "WARNING: `-d explain` is not implemented yet: b/288419130")
	}
	if m.KeepDepFile {
		fmt.Fprintln(os.Stderr, "WARNING: `-d keepdepfile` is not implemented yet")
	}
	if m.KeepRsp {
		fmt.Fprintln(os.Stderr, "WARNING: `-d keeprsp` is not implemented yet. b/288418077")
	}
	return false

}

// String returns a comma-separated list of modes.
func (m *debugMode) String() string {
	var modes []string
	if m.Stats {
		modes = append(modes, "stats")
	}
	if m.Explain {
		modes = append(modes, "explain")
	}
	if m.KeepDepFile {
		modes = append(modes, "keepdepfile")
	}
	if m.KeepRsp {
		modes = append(modes, "keeprsp")
	}
	return strings.Join(modes, ",")
}

// Set sets the flag value for each flag present.
func (m *debugMode) Set(v string) error {
	for _, s := range strings.Split(v, ",") {
		switch s {
		case "stats":
			m.Stats = true
		case "explain":
			m.Explain = true
		case "keepdepfile":
			m.KeepDepFile = true
		case "keeprsp":
			m.KeepRsp = true
		case "list":
			m.List = true
		default:
			return fmt.Errorf("unknown debug setting %q", s)
		}
	}
	return nil
}
