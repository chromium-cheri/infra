// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flags

import (
	"fmt"
)

// warnFlag is a flag.Value that can be used to parse Ninja's warning levels.
type warnFlag int

const (
	Off   warnFlag = iota // ignore this warning
	Warn                  // print this warning
	Error                 // print this warning and treat it as an error
)

// String returns the string representation of the warning level.
func (w *warnFlag) String() string {
	switch *w {
	case Off:
		return "off"
	case Warn:
		return "warn"
	case Error:
		return "error"
	default:
		panic("invalid warning level")
	}
}

// Set parses the warning level from a string.
func (w *warnFlag) Set(s string) error {
	switch s {
	case "off":
		*w = Off
	case "warn":
		*w = Warn
	case "error":
		*w = Error
	default:
		return fmt.Errorf("invalid warning level %q", s)
	}
	return nil
}
