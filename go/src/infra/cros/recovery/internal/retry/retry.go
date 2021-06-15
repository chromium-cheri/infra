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
func LimitTime(sleep, duration time.Duration, f func() error) (err error) {
	startTime := time.Now()
	maxTime := startTime.Add(duration)
	attempts := 1
	for {
		attempts++
		if err = f(); err == nil {
			log.Printf("Succeeded after %d attempts", attempts)
			return
		}
		log.Printf(
			"Retry with time limit %0.2f seconds (attemp %d, spend %.2f seconds); %s",
			duration.Seconds(),
			attempts,
			time.Now().Sub(startTime).Seconds(),
			err)
		time.Sleep(sleep)
		if time.Now().After(maxTime) {
			break
		}
	}
	return errors.Annotate(err, "retried %d attempts for %0.2f seconds", attempts, time.Now().Sub(startTime).Seconds()).Err()
}

// LimitCount retries execute function with limit by numbers attempts.
func LimitCount(count int, sleep time.Duration, f func() error) (err error) {
	attempts := 1
	for {
		if err = f(); err == nil {
			log.Printf("Succeeded after %d attempts", attempts)
			return
		}
		log.Printf("Retry with attempt limit %d (attemp %d); %s", count, attempts, err)
		time.Sleep(sleep)
		attempts++
		if attempts > count {
			break
		}
	}
	return errors.Annotate(err, "retried %d attempts", attempts).Err()
}
