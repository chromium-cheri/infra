// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package parse parses the output of run_suite, to determine test results.
package parse

import (
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

// RunSuite parses the output of run_suite.py.
func RunSuite(output string) (*steps.ExecuteResponse, error) {
	return nil, nil
}