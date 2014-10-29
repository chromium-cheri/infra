// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package time

import (
	"time"
)

// Overloaded Duration
type Duration time.Duration

// Implement flag.Value.Set
func (d *Duration) Set(value string) error {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return err
	}
	*d = Duration(duration)
	return nil
}

func (d *Duration) String() string {
	return time.Duration(*d).String()
}

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

// Tests if this Duration is the zero value.
func (d Duration) IsZero() bool {
	return time.Duration(d) == time.Duration(0)
}
