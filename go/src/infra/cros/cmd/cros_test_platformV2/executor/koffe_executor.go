// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import (
	"infra/cros/cmd/cros_test_platformV2/tools/crostoolrunner"

	"go.chromium.org/chromiumos/config/go/test/api"
)

func NewKoffeeExecutor(ctr *crostoolrunner.CrosToolRunner, resp *api.TestSuite) *FilterExecutor {
	return &FilterExecutor{Ctr: ctr, resp: resp}
}
