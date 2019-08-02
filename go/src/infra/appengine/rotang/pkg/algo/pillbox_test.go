// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// See: bugs.chromium.org/p/chromium/issues/detail?id=878462
// +build !386

package algo

import (
	"infra/appengine/rotang"
	"math/rand"
	"testing"
	"time"

	"github.com/kylelemons/godebug/pretty"
)

func TestGeneratePillbox(t *testing.T) {
	tests := []struct {
		name      string
		fail      bool
		cfg       *rotang.Configuration
		start     time.Time
		previous  []rotang.ShiftEntry
		members   []rotang.Member
		numShifts int
		want      []rotang.ShiftEntry
	}{
		{
			name: "Two new sheriffs",
			fail: false,
			cfg: &rotang.Configuration{
				Config: rotang.Config{
					Name: "Test Rota",
					Shifts: rotang.ShiftConfig{
						Length: 1,
						Skip:   0,
						Shifts: []rotang.Shift{
							{
								Name:     "",
								Duration: time.Hour * 24,
							},
						},
						ShiftMembers: 1,
						Generator:    "Pillbox",
					},
				},
			},
			start:     midnight.Add(-time.Hour * 24 * 10),
			previous:  stringToShifts("", ""),
			members:   stringToMembers("AB", time.UTC),
			numShifts: 10,
			want:      stringToShifts("ABABABABAB", ""),
		},
		{
			name: "Four old, one new",
			fail: false,
			cfg: &rotang.Configuration{
				Config: rotang.Config{
					Name: "Test Rota",
					Shifts: rotang.ShiftConfig{
						Length: 1,
						Skip:   0,
						Shifts: []rotang.Shift{
							{
								Name:     "",
								Duration: time.Hour * 24,
							},
						},
						ShiftMembers: 1,
						Generator:    "Pillbox",
					},
				},
			},
			start:     midnight.Add(-time.Hour * 24 * 10),
			previous:  stringToShifts("ABCDABCD", ""),
			members:   stringToMembers("ABCDE", time.UTC),
			numShifts: 10,
			want:      stringToShifts("EABCDEABCD", ""),
		},
	}

	rand.Seed(1)

	as := New()
	as.Register(NewPillbox())
	generator, err := as.Fetch("Pillbox")
	if err != nil {
		t.Fatalf("as.Fetch(%q) failed: %v", "Pillbox", err)
	}

	for _, tst := range tests {
		shifts, err := generator.Generate(tst.cfg, tst.start, tst.previous, tst.members, tst.numShifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Generate(_) = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}
		if diff := pretty.Compare(tst.want, shifts); diff != "" {
			t.Errorf("%s: Generate(_) differs -want +got: %s", tst.name, diff)
		}
	}
}
