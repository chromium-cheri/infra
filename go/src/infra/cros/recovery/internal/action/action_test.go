// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
	"testing"
)

func TestRunExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	in := &Input{}
	const actionExecWrong = "wrong_name"
	const actionExecGood = "dummy_pass"
	const actionExecBad = "dummy_fail"
	t.Run("Incorrect name", func(t *testing.T) {
		r := RunExec(ctx, actionExecWrong, in)
		if r.Status != StatusFail {
			t.Errorf("Expected to have status Fail")
		}
		if r.Explanation != "RunExec \"wrong_name\": unknown exec function" {
			t.Errorf("Did not have expected explanation")
		}
	})
	t.Run("Good exec", func(t *testing.T) {
		r := RunExec(ctx, actionExecGood, in)
		if r.Status != StatusPass {
			t.Errorf("Expected to have status Pass")
		}
		if r.Explanation != "Passed" {
			t.Errorf("Did not have expected explanation")
		}
	})

	t.Run("Bad exec", func(t *testing.T) {
		r := RunExec(ctx, actionExecBad, in)
		if r.Status != StatusFail {
			t.Errorf("Expected to have status Fail")
		}
		if r.Explanation != "Failed" {
			t.Errorf("Did not have expected explanation")
		}
	})
}
