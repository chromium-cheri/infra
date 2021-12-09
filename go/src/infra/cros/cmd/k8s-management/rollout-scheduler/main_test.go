// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"
	"time"
)

type fakeDownloader struct {
	content string
}

func (d *fakeDownloader) download(string) (string, error) {
	return d.content, nil
}

func TestSchedule(t *testing.T) {
	t.Parallel()
	blockWindows := `
- start_date: 2021-11-20
  inclusive_end_date: 2021-11-30
- start_date: 2021-12-16
  inclusive_end_date: 2022-01-03
`
	tz, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatalf("failed to load time zone: %s", err)
	}
	tests := []struct {
		name string
		date time.Time
		want bool
	}{
		{
			name: "a blocked date",
			date: time.Date(2021, time.December, 26, 0, 0, 0, 0, tz),
			want: true,
		},
		{
			name: "an allowed date",
			date: time.Date(2021, time.April, 1, 0, 0, 0, 0, tz),
			want: false,
		},
		{
			name: "blocked on starting date",
			date: time.Date(2021, time.December, 16, 0, 0, 1, 0, tz),
			want: true,
		},
		{
			name: "blocked on ending date",
			date: time.Date(2022, time.January, 03, 12, 0, 0, 0, tz),
			want: true,
		},
	}
	s := schedule{
		downloader: &fakeDownloader{content: blockWindows},
		timeZone:   tz,
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := s.isBlocked(tc.date)
			if got != tc.want {
				t.Errorf("isBlocked(%v) = %v, want %v", tc.date, got, tc.want)
			}

		})
	}
}
