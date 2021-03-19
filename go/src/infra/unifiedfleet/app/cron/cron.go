// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cron

import (
	"context"
	"time"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/runtime/paniccatcher"
)

type DurationType int

const (
	EVERY    = iota // Run the task every minInterval
	HOURLY          // Run the task every hour. At minInterval(<60 Minutes) after the hour
	DAILY           // Run the task every day. At minInterval(<24 Hours) after 00:00
	WEEKDAYS        // Run the task every weekday. At minInterval(<24 Hours) after 00:00
	WEEKEND         // Run the task everyweekend. At minInterval(<48Hours) after 00:00
)

// Run runs f repeatedly, until the context is cancelled.
//
// Ensures f is not called too often (minInterval).
func Run(ctx context.Context, minInterval time.Duration, d DurationType, f func(context.Context) error) {
	defer logging.Warningf(ctx, "Exiting cron")

	// call calls f and catches a panic, will stop once the whole context is cancelled.
	call := func(ctx context.Context) error {
		defer paniccatcher.Catch(func(p *paniccatcher.Panic) {
			logging.Errorf(ctx, "Caught panic: %s\n%s", p.Reason, p.Stack)
		})
		return f(ctx)
	}

	for {
		start := clock.Now(ctx)
		var trigTime time.Time
		switch d {
		case EVERY:
			// Just add the interval specified to the start time.
			trigTime = start.Add(minInterval)

		case HOURLY:
			if minInterval >= 60*time.Minute {
				logging.Warningf(ctx, "Ignoring %v interval in Hourly mode (>= 60 mins)", minInterval)
				// Trigger the next hour
				trigTime = start.Truncate(time.Hour).Add(1 * time.Hour)
			} else {
				trigTime = start.Truncate(time.Hour).Add(minInterval) // Time to trigger
			}
			if !trigTime.After(start) {
				// Trig time has passed. Add an hour
				trigTime = trigTime.Add(time.Hour)
			}

		case DAILY:
			if minInterval >= 24*time.Hour {
				logging.Warningf(ctx, "Ignoring %v interval in Daily mode (>= 24 hours)", minInterval)
				// Trigger the next day
				trigTime = start.Truncate(24 * time.Hour).Add(24 * time.Hour)
			} else {
				trigTime = start.Truncate(24 * time.Hour).Add(minInterval) // Time to trigger
			}
			if !trigTime.After(start) {
				// Trig time has passed. Try tomorrow
				trigTime = trigTime.Add(24 * time.Hour)
			}

		case WEEKDAYS:
			if minInterval >= 24*time.Hour {
				logging.Warningf(ctx, "Ignoring %v interval in Daily mode (>= 24 hours)", minInterval)
				// Trigger the next day
				trigTime = start.Truncate(24 * time.Hour).Add(24 * time.Hour)
			} else {
				trigTime = start.Truncate(24 * time.Hour).Add(minInterval) // Time to trigger
			}
			if !trigTime.After(start) {
				// Past the time to trigger today. Try tomorrow.
				trigTime = trigTime.Add(24 * time.Hour)
			}
			if trigTime.Weekday() == time.Sunday {
				// Try Monday
				trigTime = trigTime.Add(24 * time.Hour)
			}
			if trigTime.Weekday() == time.Saturday {
				// Try Monday
				trigTime = trigTime.Add(2 * 24 * time.Hour)
			}

		case WEEKEND:
			if minInterval >= 24*time.Hour {
				logging.Warningf(ctx, "Ignoring %v interval in Daily mode (>= 24 hours)", minInterval)
				// Trigger the next day
				trigTime = start.Truncate(24 * time.Hour).Add(24 * time.Hour)
			} else {
				trigTime = start.Truncate(24 * time.Hour).Add(minInterval) // Time to trigger
			}
			if !trigTime.After(start) {
				// Past the time to trigger today. Try tomorrow.
				trigTime = trigTime.Add(24 * time.Hour)
			}
			switch trigTime.Weekday() {
			case time.Monday:
				// Try Saturday
				trigTime = trigTime.Add(5 * 24 * time.Hour)
			case time.Tuesday:
				// Try Saturday
				trigTime = trigTime.Add(4 * 24 * time.Hour)
			case time.Wednesday:
				// Try Saturday
				trigTime = trigTime.Add(3 * 24 * time.Hour)
			case time.Thursday:
				// Try Saturday
				trigTime = trigTime.Add(2 * 24 * time.Hour)
			case time.Friday:
				// Try Saturday
				trigTime = trigTime.Add(1 * 24 * time.Hour)
			}
		}

		// Wait until trigTime.
		if sleep := time.Until(trigTime); sleep > 0 {
			// Add jitter: +10% of sleep time to desynchronize cron jobs.
			sleep = sleep + time.Duration(mathrand.Intn(ctx, int(sleep/10)))
			select {
			case <-time.After(sleep):
			case <-ctx.Done():
				return
			}
		}

		if err := call(ctx); err != nil {
			logging.Errorf(ctx, "Iteration failed: %s", err)
		}

	}
}
