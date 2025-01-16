// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package syntax

import (
	"fmt"
)

type Error struct {
	location  Location
	ranges    []LocationRange
	message   string
	helpText  string
	subErrors []Error
}

func (e Error) Error() string {
	return fmt.Sprintf("syntax error at %s: \"%s\"", e.location.Describe(true), e.message)
}

func (e Error) Location() Location {
	return e.location
}

func (e Error) Message() string {
	return e.message
}

func (e Error) HelpText() string {
	return e.helpText
}

func (e Error) SubErrors() []Error {
	return e.subErrors
}
