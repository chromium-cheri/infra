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

func TestGenerateTZPillbox(t *testing.T) {
	vladivostok, err := time.LoadLocation("Asia/Vladivostok")
	if err != nil {
		t.Fatalf("time.LoadLocation() failed: %v", err)
	}
	pacific, err := time.LoadLocation(pacificTZ)
	if err != nil {
		t.Fatalf("time.LoadLocation(pacific) failed: %v", err)
	}

	members := stringToMembers("ABC", time.UTC)
	members = append(members, stringToMembers("DEF", vladivostok)...)
	members = append(members, stringToMembers("GHI", pacific)...)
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
			name: "Three sheriffs in each region",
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
						Generator:    "TZPillbox",
					},
				},
			},
			start:     midnight,
			previous:  stringToShifts("", ""),
			members:   members,
			numShifts: 10,
			want: []rotang.ShiftEntry{
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "G@G.com",
							ShiftName: "",
						},
						{
							Email:     "D@D.com",
							ShiftName: "",
						},
						{
							Email:     "A@A.com",
							ShiftName: "",
						},
					},
					StartTime: midnight,
					EndTime:   midnight.Add(fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "H@H.com",
							ShiftName: "",
						},
						{
							Email:     "E@E.com",
							ShiftName: "",
						},
						{
							Email:     "B@B.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(fullDay),
					EndTime:   midnight.Add(2 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "I@I.com",
							ShiftName: "",
						},
						{
							Email:     "F@F.com",
							ShiftName: "",
						},
						{
							Email:     "C@C.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(2 * fullDay),
					EndTime:   midnight.Add(3 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "G@G.com",
							ShiftName: "",
						},
						{
							Email:     "D@D.com",
							ShiftName: "",
						},
						{
							Email:     "A@A.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(3 * fullDay),
					EndTime:   midnight.Add(4 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "H@H.com",
							ShiftName: "",
						},
						{
							Email:     "E@E.com",
							ShiftName: "",
						},
						{
							Email:     "B@B.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(4 * fullDay),
					EndTime:   midnight.Add(5 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "I@I.com",
							ShiftName: "",
						},
						{
							Email:     "F@F.com",
							ShiftName: "",
						},
						{
							Email:     "C@C.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(5 * fullDay),
					EndTime:   midnight.Add(6 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "G@G.com",
							ShiftName: "",
						},
						{
							Email:     "D@D.com",
							ShiftName: "",
						},
						{
							Email:     "A@A.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(6 * fullDay),
					EndTime:   midnight.Add(7 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "H@H.com",
							ShiftName: "",
						},
						{
							Email:     "E@E.com",
							ShiftName: "",
						},
						{
							Email:     "B@B.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(7 * fullDay),
					EndTime:   midnight.Add(8 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "I@I.com",
							ShiftName: "",
						},
						{
							Email:     "F@F.com",
							ShiftName: "",
						},
						{
							Email:     "C@C.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(8 * fullDay),
					EndTime:   midnight.Add(9 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
				{
					Name: "",
					OnCall: []rotang.ShiftMember{
						{
							Email:     "G@G.com",
							ShiftName: "",
						},
						{
							Email:     "D@D.com",
							ShiftName: "",
						},
						{
							Email:     "A@A.com",
							ShiftName: "",
						},
					},
					StartTime: midnight.Add(9 * fullDay),
					EndTime:   midnight.Add(10 * fullDay),
					Comment:   "",
					EvtID:     "",
				},
			},
		},
	}

	rand.Seed(1)

	as := New()
	as.Register(NewTZPillbox())
	generator, err := as.Fetch("TZPillbox")
	if err != nil {
		t.Fatalf("as.Fetch(%q) failed: %v", "TZPillbox", err)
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
