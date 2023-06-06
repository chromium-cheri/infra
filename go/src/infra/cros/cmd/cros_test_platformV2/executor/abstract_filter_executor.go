// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_platformV2/tools/crostoolrunner"

	"go.chromium.org/chromiumos/config/go/test/api"
)

type FilterExecutor struct {
	Ctr  *crostoolrunner.CrosToolRunner
	resp *api.TestSuite
}

func (ex *FilterExecutor) Execute(ctx context.Context, cmd string) error {
	if cmd == "run" {
		return nil // Call/run the binary inside the executing container.
	} else if cmd == "init" {
		// TODO, consider moving this to "process", and adjusting process to meet our needs.
		return nil // containers.StartContainer(ex.Ctr, "cros-test-finder", "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:drallion-cq.R114-15405.0.0-80071-8785172826928951169")
	} else if cmd == "stop" {
		return nil // Stop containers.
	}
	return fmt.Errorf("invalid command given: %s\n", cmd)
}
