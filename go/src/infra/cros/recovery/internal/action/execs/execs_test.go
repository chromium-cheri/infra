// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"testing"
)

func TestRunExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const actionExecWrong = "wrong_name"
	const actionExecGood = "sample_pass"
	const actionExecBad = "sample_fail"
	t.Run("Incorrect name", func(t *testing.T) {
		r := Run(ctx, actionExecWrong, nil, nil)
		if r.Status != StatusFail {
			t.Errorf("Expected to have status Fail")
		}
		if r.Explanation != "Exec \"wrong_name\": function not found" {
			t.Errorf("Did not have expected explanation. Got: %q", r.Explanation)
		}
	})
	t.Run("Good sample", func(t *testing.T) {
		r := Run(ctx, actionExecGood, nil, nil)
		if r.Status != StatusPass {
			t.Errorf("Expected to have status Pass")
		}
		if r.Explanation != "Passed" {
			t.Errorf("Did not have expected explanation")
		}
	})

	t.Run("Bad sample", func(t *testing.T) {
		r := Run(ctx, actionExecBad, nil, nil)
		if r.Status != StatusFail {
			t.Errorf("Expected to have status Fail")
		}
		if r.Explanation != "Failed" {
			t.Errorf("Did not have expected explanation")
		}
	})
}
