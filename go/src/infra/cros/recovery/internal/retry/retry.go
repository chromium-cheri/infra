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
	maxTime := time.Now().Add(duration)
	var attempts int
	for {
		attempts++
		if err = f(); err == nil {
			return
		}
		log.Println("fail with error:", err)
		time.Sleep(sleep)
		if time.Now().After(maxTime) {
			break
		}
	}

	return errors.Reason("after %d attempts, last error: %s", attempts, err).Err()
}

// LimitCount retries execute function with limit by numbers attempts.
func LimitCount(count int, sleep time.Duration, f func() error) (err error) {
	var attempts int
	for {
		if err = f(); err == nil {
			return
		}
		log.Println("fail with error:", err)
		time.Sleep(sleep)
		attempts++
		if attempts >= count {
			break
		}
	}
	return errors.Reason("after %d attempts, last error: %s", attempts, err).Err()
}
