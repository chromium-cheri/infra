// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package algo

import (
	"infra/appengine/rotang"
	"math"
	"math/rand"
	"time"
)

// Pillbox implement a rota Generator scheduling members to shifts more
// fairly than Fair.
type Pillbox struct {
}

var _ rotang.RotaGenerator = &Pillbox{}

// NewPillbox returns an instance of the Pillbox generator.
func NewPillbox() *Pillbox {
	return &Pillbox{}
}

// TZConsider indicates if the generator considered the TimeZones of members.
func (r *Pillbox) TZConsider() bool {
	return false
}

// Generate generates shifts while trying to equalize the ratio of sheriffing
// days to working days among all members.
func (r *Pillbox) Generate(sc *rotang.Configuration, start time.Time, previous []rotang.ShiftEntry, members []rotang.Member, shiftsToSchedule int) ([]rotang.ShiftEntry, error) {
	assignments := makePillbox(members, previous, start, shiftsToSchedule)
	return MakeShifts(sc, start, HandleShiftMembers(sc, assignments), shiftsToSchedule), nil
}

// ChromeDate is the number of days since Chrome's birthday, 2008 Sep 2.
type ChromeDate int

// MemberHistory contains a Member and their history in a format that is easy
// for the algorithm to handle.
type MemberHistory struct {
	member          rotang.Member
	sheriffingDates []ChromeDate
	workingDates    []ChromeDate
}

func ordinalDate(t time.Time) int64 {
	return t.Unix() / (60 * 60 * 24)
}

var chromeBirthdate = ordinalDate(time.Date(2008, time.September, 2, 0, 0, 0, 0, time.UTC))

func chromeDate(t time.Time) ChromeDate {
	return ChromeDate(ordinalDate(t) - chromeBirthdate)
}

func makeMemberHistory(member rotang.Member, previous []rotang.ShiftEntry) (hist MemberHistory) {
	hist.member = member
	for _, shift := range previous {

		found := false
		for _, oncall := range shift.OnCall {
			if oncall.Email == member.Email {
				found = true
				break
			}
		}

		for d := chromeDate(shift.StartTime); d < chromeDate(shift.EndTime); d++ {
			hist.workingDates = append(hist.workingDates, d)
			if found {
				hist.sheriffingDates = append(hist.sheriffingDates, d)
			}
		}
	}
	return hist
}

func makePillbox(members []rotang.Member, previous []rotang.ShiftEntry, start time.Time, shiftsToSchedule int) (assignments []rotang.Member) {
	// Transform members into a structure that is easier for this algorithm to
	// process.
	var histories []MemberHistory
	for _, member := range members {
		histories = append(histories, makeMemberHistory(member, previous))
	}

	startDate := chromeDate(start)
	historyDays := ChromeDate(shiftsToSchedule * 2)
	var minSheriffingDayRatio float64
	for i := 0; i < shiftsToSchedule; i++ {
		today := startDate + ChromeDate(i)

		minSheriffingDayRatio = 1
		for _, history := range histories {
			minSheriffingDayRatio = math.Min(minSheriffingDayRatio, history.sheriffingDayRatio())
		}

		// Add a tolerance for float equality.
		minSheriffingDayRatio += 0.001

		var candidates []MemberHistory
		for _, history := range histories {
			if history.sheriffingDayRatio() <= minSheriffingDayRatio {
				candidates = append(candidates, history)
			}
		}
		winner := candidates[rand.Int()%len(candidates)].member

		assignments = append(assignments, winner)

		for hi := 0; hi < len(histories); hi++ {
			histories[hi].tick(winner.Email, today, historyDays)
		}
	}
	return assignments
}

func (m *MemberHistory) sheriffingDayRatio() float64 {
	if len(m.workingDates) == 0 {
		return 0
	}
	return float64(len(m.sheriffingDates)) / float64(len(m.workingDates))
}

func (m *MemberHistory) tick(winner string, today ChromeDate, historyDays ChromeDate) {
	startDate := today - historyDays

	// Filter pre-history dates out of workingDates and add today.
	var newWorkingDates []ChromeDate
	for _, d := range m.workingDates {
		if d > startDate {
			newWorkingDates = append(newWorkingDates, d)
		}
	}
	m.workingDates = append(newWorkingDates, today)

	// Filter pre-history dates out of sheriffingDates and add today if m is
	// winner.
	var newSheriffingDates []ChromeDate
	for _, d := range m.sheriffingDates {
		if d > startDate {
			newSheriffingDates = append(newSheriffingDates, d)
		}
	}
	if m.member.Email == winner {
		newSheriffingDates = append(newSheriffingDates, today)
	}
	m.sheriffingDates = newSheriffingDates
}

// Name returns the name of this Generator.
func (r *Pillbox) Name() string {
	return "Pillbox"
}
