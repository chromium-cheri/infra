// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package helper

import (
	"context"
	"testing"
)

func TestNewHelpCommand(t *testing.T) {
	t.Parallel()

	r := New()
	if r == nil {
		t.Errorf("NewHelpCommand() = nil, want non-nil")
	}
}

func TestHelpCommand_Run(t *testing.T) {
	t.Parallel()

	r := New()
	err := r.Run(context.Background())
	if err != nil {
		t.Errorf("Run() error = %v, want nil", err)
	}
}
