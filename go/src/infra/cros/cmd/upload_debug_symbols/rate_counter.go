// Copyright 2022 The Chromium OS Authors. All rights reserved. Use of this
// source code is governed by a BSD-style license that can be found in the
// LICENSE file.

package main

import "time"

// RateCounter counts the number of events recently happened.
type RateCounter struct {
	window  time.Duration
	history []time.Time
}

func NewRateCounter(window time.Duration) *RateCounter {
	return &RateCounter{window: window}
}

func (r *RateCounter) Add(i time.Time) {
	r.history = append(r.history, i)
	r.removeStaleHistory(i)
}

func (r *RateCounter) GetRate(current time.Time) int {
	r.removeStaleHistory(current)
	return len(r.history)
}

func (r *RateCounter) removeStaleHistory(current time.Time) {
	for len(r.history) > 0 && current.Sub(r.history[0]) > r.window {
		r.history[0] = time.Time{}
		r.history = r.history[1:]
	}
}
