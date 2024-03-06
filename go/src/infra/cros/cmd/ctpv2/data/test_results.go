// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package data

import (
	"fmt"
	"strings"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
)

type TestResults struct {
	Suite         string
	Key           string // board-model-variant
	TopLevelError *error
	Results       *skylab_test_runner.Result
	Attempt       int // 0 means no retry
	BuildUrl      string
}

type TestResultList []*TestResults

func (a TestResultList) Len() int           { return len(a) }
func (a TestResultList) Less(i, j int) bool { return a[i].Attempt < a[j].Attempt }
func (a TestResultList) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

type BotParamsRejectedError struct {
	Key          string
	RejectedDims []string
}

func (e *BotParamsRejectedError) Error() string {
	return fmt.Sprintf("bot params rejected for: %s", strings.Join(e.RejectedDims, ", "))
}

type EnumerationError struct {
	SuiteName string
}

func (e *EnumerationError) Error() string {
	return fmt.Sprintf("no test found for suite `%s`", e.SuiteName)
}
