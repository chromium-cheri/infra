package logging

// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Dest is the destination for all logging
// messages
var Dest io.Writer = os.Stderr

// RealLevel is the underlying log level.
var realLevel int = 1

const Debug = 0
const Info = 1
const Warning = 2
const Error = 3

func SetLevel(level string) error {
	switch strings.ToLower(level) {
	case "debug":
		realLevel = Debug
		return nil
	case "", "info":
		realLevel = Info
		return nil
	case "warning":
		realLevel = Warning
		return nil
	case "error":
		realLevel = Error
		return nil
	}
	return fmt.Errorf("log level %q is not valid", level)
}

func Writef(level int, fmtString string, args ...interface{}) (int, error) {
	// write the message if the message's level is high enough
	if level >= realLevel {
		return fmt.Fprintf(Dest, fmtString, args...)
	}
	return 0, nil
}

func Debugf(fmtString string, args ...interface{}) (int, error) {
	return Writef(Debug, fmtString, args...)
}
