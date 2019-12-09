// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package clients interacts with different external clients.
package clients

import (
	"fmt"
	"net/url"
	"time"

	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"

	invDs "infra/libs/cros/lab_inventory/datastore"
)

const labConfigQueue = "flush-labconfig-to-bq"

// timeFormat for formatting time.Time to string.
// https://golang.org/pkg/time/#Time.Format
const timeFormat = "2006-01-02T15:04:05:0000"

// EnqueueFlushDeviceJobs enqueues jobs for flushing device to bigquery.
func EnqueueFlushDeviceJobs(ctx context.Context, passed []invDs.DeviceOpResult) error {
	hostnames := make([]string, 0, len(passed))
	for _, p := range passed {
		hostnames = append(hostnames, p.Entity.Hostname)
	}
	logging.Infof(ctx, "enqueue flush jobs for hosts: %#v", hostnames)
	curTime := time.Now().UTC().Format(timeFormat)
	return taskqueue.Add(ctx, labConfigQueue, labConfigTask(hostnames, curTime))
}

func labConfigTask(hostnames []string, taskName string) *taskqueue.Task {
	values := url.Values{}
	for _, h := range hostnames {
		values.Add("hostnames", h)
	}
	return taskqueue.NewPOSTTask(fmt.Sprintf("/internal/task/bq/labconfig/%s", taskName), values)
}
