// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package retry provides retry methods.
package retry

import (
	"log"
	"time"

	"go.chromium.org/luci/common/errors"
)

// LimitTime retries execute function in giving time duration.
func LimitTime(interval, duration time.Duration, f func() error) (err error) {
	startTime := time.Now()
	maxTime := startTime.Add(duration)
	var attempts int
	for {
		attempts++
		if err = f(); err == nil {
			log.Printf(
				"Succeeded after %d attempts, spend %0.2f seconds",
				attempts,
				time.Now().Sub(startTime).Seconds())
			return
		}
		log.Printf(
			"Attempt %d (used %0.2f of %0.2f seconds), error: %s",
			attempts,
			time.Now().Sub(startTime).Seconds(),
			duration.Seconds(),
			err)
		time.Sleep(interval)
		if time.Now().After(maxTime) {
			break
		}
	}
	return errors.Annotate(err, "retried %d attempts for %0.2f seconds", attempts, time.Now().Sub(startTime).Seconds()).Err()
}

// LimitCount retries execute function with limit by numbers attempts.
func LimitCount(count int, interval time.Duration, f func() error) (err error) {
	var attempts int
	for {
		attempts++
		if err = f(); err == nil {
			log.Printf("Succeeded after %d attempts", attempts)
			return
		}
		log.Printf("Attempts %d of %d, error: %s", attempts, count, err)
		if attempts >= count {
			break
		}
		time.Sleep(interval)
	}
	return errors.Annotate(err, "retried %d attempts", attempts).Err()
}
