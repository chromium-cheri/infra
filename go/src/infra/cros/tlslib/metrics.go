// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlslib

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/target"
)

var programName = filepath.Base(os.Args[0])

var (
	provisionDutCounter = metric.NewCounter(
		"chromeos/tls/provisiondut/count",
		"TLS ProvisionDut counter",
		nil)
)

type metricsClient struct {
	ctx context.Context
}

func metricsSetup(ctx context.Context) *metricsClient {
	if err := tsmon.InitializeFromFlags(ctx, tsmonFlags()); err != nil {
		log.Printf("Failed to initialize tsmon: %s", err)
	}
	return &metricsClient{
		ctx: ctx,
	}
}

func (c *metricsClient) close() {
	tsmon.Shutdown(c.ctx)
}

func tsmonFlags() *tsmon.Flags {
	fl := tsmon.NewFlags()
	fl.Flush = tsmon.FlushManual
	fl.Target.SetDefaultsFromHostname()
	fl.Target.TargetType = target.TaskType
	fl.Target.TaskServiceName = programName
	fl.Target.TaskJobName = programName
	return &fl
}
