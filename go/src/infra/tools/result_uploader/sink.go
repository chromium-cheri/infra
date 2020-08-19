// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"go.chromium.org/luci/common/errors"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

// sinkClient uploads test results and artifacts via ResultSink.
// TODO(crbug.com/1108016): Implement.
type sinkClient struct {
}

// sink uploads test results and artifacts to result sink.
// TODO(crbug.com/1108016): Implement.
func (c *sinkClient) sink(res []*sinkpb.TestResult) error {
	return errors.New("not implemented yet")
}
