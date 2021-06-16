// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package retry provides retry methods.
package retry

import (
	"context"
	"log"
	"time"

	"go.chromium.org/luci/common/errors"
)

// TODO(otabek@): Migrate to custom logger interface.
// Note: Context is required for all retries and will be used with new logger in further CLs.

// WithTimeout retries execute function in giving time duration.
func WithTimeout(ctx context.Context, interval, duration time.Duration, f func() error, retryName string) (err error) {
	startTime := time.Now()
	maxTime := startTime.Add(duration)
	var attempts int
	for {
		attempts++
		if err = f(); err == nil {
			log.Printf(
				"Retry %q: succeeded after %d attempts, spent %0.2f seconds",
				retryName,
				attempts,
				time.Now().Sub(startTime).Seconds())
			return
		}
		log.Printf(
			"Retry %q: attempt %d (used %0.2f of %0.2f seconds), error: %s",
			retryName,
			attempts,
			time.Now().Sub(startTime).Seconds(),
			duration.Seconds(),
			err)
		if time.Now().Add(interval).After(maxTime) {
			break
		}
		time.Sleep(interval)
	}
	return errors.Annotate(err, "retried %d attempts for %0.2f seconds", attempts, time.Now().Sub(startTime).Seconds()).Err()
}

// LimitCount retries execute function with limit by numbers attempts.
func LimitCount(ctx context.Context, count int, interval time.Duration, f func() error, retryName string) (err error) {
	var attempts int
	for {
		attempts++
		if err = f(); err == nil {
			log.Printf("Retry %q: succeeded after %d attempts", retryName, attempts)
			return
		}
		log.Printf("Retry %q: attempts %d of %d, error: %s", retryName, attempts, count, err)
		if attempts >= count {
			break
		}
		time.Sleep(interval)
	}
	return errors.Annotate(err, "retried %d attempts", attempts).Err()
}
