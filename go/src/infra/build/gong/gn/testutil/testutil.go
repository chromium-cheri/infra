// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package testutil contains utilities to help test gong.
package testutil

import (
	"testing"

	"go.chromium.org/infra/build/gong/gn/syntax"
)

// SyntaxError retrieves the syntax error from the error, validating that it has the correct type.
func SyntaxError(t *testing.T, err error, kind syntax.ErrKind, msg string) *syntax.Error {
	if e, ok := err.(*syntax.Error); ok {
		if e.Kind() != kind {
			t.Errorf("%s error = %+v (type %v); want type %v", msg, err, e.Kind(), kind)
		}
		return e
	}
	t.Errorf("%s error = %v; want a syntax.Error", msg, err)
	return nil
}
