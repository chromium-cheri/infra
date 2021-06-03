// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logging

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Dest is the destination for all logging messages.
var dest io.Writer = os.Stderr

// RealLevel is the underlying log level.
var realLevel int = infoLevel

// LogLevel is an alias for ints.
// TODO(gregorynisbet): Change logLevel to a non-alias.
type logLevel = int

const (
	debugLevel = logLevel(iota)
	infoLevel
	warningLevel
	errorLevel
)

// SetLevel changes the log level that is currently in effect program-wide.
func SetLevel(level string) error {
	switch strings.ToLower(level) {
	case "debug":
		realLevel = debugLevel
		return nil
	case "", "info":
		realLevel = infoLevel
		return nil
	case "warning":
		realLevel = warningLevel
		return nil
	case "error":
		realLevel = errorLevel
		return nil
	}
	return fmt.Errorf("log level %q is not valid", level)
}

// Writef writes a formatted message and a given level.
func Writef(level int, fmtString string, args ...interface{}) (int, error) {
	// We only write the message if the message's level is high enough.
	if level >= realLevel {
		return fmt.Fprintf(dest, fmtString, args...)
	}
	return 0, nil
}

// Debugf writes a message at the debug level.
func Debugf(fmtString string, args ...interface{}) (int, error) {
	return Writef(debugLevel, fmtString, args...)
}
