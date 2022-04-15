// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/logger/metrics"
)

// CountFailedRepairFromMetrics determines the number of failed PARIS repair task
// since the last successful PARIS repair task.
func CountFailedRepairFromMetrics(ctx context.Context, taskName string, info *execs.ExecInfo) (int, error) {
	metric := info.RunArgs.Metrics
	if metric == nil {
		return 0, errors.Reason("count failed repair from karte: karte metric has not been initialized").Err()
	}
	karteQuery := &metrics.Query{
		//TODO(gregorynisbet): When karte's Search API is capable of taking in asset tag,
		// change the query to use asset tag instead of using hostname.
		Hostname:   info.RunArgs.DUT.Name,
		ActionKind: fmt.Sprintf(metrics.PerResourceTaskKindGlob, taskName),
	}
	queryRes, err := metric.Search(ctx, karteQuery)
	if err != nil {
		return 0, errors.Annotate(err, "count failed repair from karte").Err()
	}
	matchedQueryResCount := len(queryRes.Actions)
	if matchedQueryResCount == 0 {
		return 0, nil
	}
	var failedRepairCount int
	for i := 0; i < matchedQueryResCount; i++ {
		if queryRes.Actions[i].Status == metrics.ActionStatusSuccess {
			// since we are counting the number of failed repair tasks after last successful task.
			// when we are encountering the successful record,that mean we reached latest success task
			// and we need stop counting it.
			break
		}
		failedRepairCount += 1
	}
	return failedRepairCount, nil
}

// DurationUSBDeviceLast determines the time elapsed since last time the USB-Drive
// on the current hostname being replaced.
func DurationUSBDeviceLast(ctx context.Context, info *execs.ExecInfo) (time.Duration, error) {
	metric := info.RunArgs.Metrics
	if metric == nil {
		return 0, errors.Reason("duration usb device last: karte metric has not been initialized").Err()
	}
	karteQuery := &metrics.Query{
		//TODO(gregorynisbet): When karte's Search API is capable of taking in asset tag,
		// change the query to use asset tag instead of using hostname.
		Hostname:   info.RunArgs.DUT.Name,
		ActionKind: metrics.USBkeyDetectionKind,
	}
	queryRes, err := metric.Search(ctx, karteQuery)
	if err != nil {
		return 0, errors.Annotate(err, "duration usb device last").Err()
	}
	matchedQueryResCount := len(queryRes.Actions)
	if matchedQueryResCount == 0 {
		return 0, errors.Reason("duration usb device last: no previous usb detection record found for this hostname: %q", info.RunArgs.DUT.Name).Err()
	}
	// Grabbing the most recent Karte response for the USB detection event.
	karteAction := queryRes.Actions[0]
	lastDetectionTime := karteAction.StopTime
	timeElapsed := time.Now().Sub(lastDetectionTime)
	log.Infof(ctx, "Time elapsed since last time USB-Drive replacement on hostname: %s: %v", info.RunArgs.DUT.Name, timeElapsed)
	return timeElapsed, nil
}
