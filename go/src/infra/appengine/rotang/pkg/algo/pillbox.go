// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package algo

import (
	"infra/appengine/rotang"
	"math"
	"math/rand"
	"sort"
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
	assignments := makePillbox(members, previous, start, shiftsToSchedule, sc.Config.Shifts.Length)

	sc.Config.Shifts.ShiftMembers = 1
	return MakeShifts(sc, start, HandleShiftMembers(sc, assignments), shiftsToSchedule), nil
}

func ordinalDate(t time.Time) int32 {
	return int32(t.Unix() / (60 * 60 * 24))
}

var chromeBirthdate = ordinalDate(time.Date(2008, time.September, 2, 0, 0, 0, 0, time.UTC))

// ChromeDate is the number of days since Chrome's birthday, 2008 Sep 2.
// (2^15) days is 89 years.
type ChromeDate int16

func toChromeDate(t time.Time) ChromeDate {
	return ChromeDate(ordinalDate(t) - chromeBirthdate)
}

// MemberHistory contains a Member and their history in a format that is easy
// for the algorithm to handle.
type MemberHistory struct {
	member          rotang.Member
	sheriffingDates []ChromeDate
	workingDates    []ChromeDate
}

func (m *MemberHistory) sheriffingDayRatio() float64 {
	if len(m.workingDates) == 0 {
		return 0
	}
	return float64(len(m.sheriffingDates)) / float64(len(m.workingDates))
}

func (m *MemberHistory) lastSheriffDate() ChromeDate {
	return m.sheriffingDates[len(m.sheriffingDates)-1]
}

type byRecent []MemberHistory

func (b byRecent) Less(i, j int) bool {
	if len(b[i].sheriffingDates) == 0 {
		return false
	}
	if len(b[j].sheriffingDates) == 0 {
		return true
	}
	return b[i].lastSheriffDate() < b[j].lastSheriffDate()
}

func (b byRecent) Len() int {
	return len(b)
}

func (b byRecent) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

func wasOOO(member rotang.Member, d ChromeDate) bool {
	// TODO Refactor for performance.
	for _, ooo := range member.OOO {
		for oooDate := toChromeDate(ooo.Start); oooDate < toChromeDate(ooo.Start.Add(ooo.Duration)); oooDate++ {
			if oooDate == d {
				return true
			}
		}
	}
	return false
}

func makeMemberHistory(member rotang.Member, previous []rotang.ShiftEntry, historyStart ChromeDate) (hist MemberHistory) {
	hist.member = member

	firstSheriffingDate := ChromeDate(0x7fff)
	for _, shift := range previous {
		wasSheriffing := false
		for _, oncall := range shift.OnCall {
			if oncall.Email == member.Email {
				wasSheriffing = true
				d := toChromeDate(shift.StartTime)
				if d < firstSheriffingDate {
					firstSheriffingDate = d
				}
				break
			}
		}

		for d := toChromeDate(shift.StartTime); d < toChromeDate(shift.EndTime); d++ {
			// Don't add d to workingDates if the member hadn't been added to the
			// rotation yet or was OOO.
			if d < firstSheriffingDate || wasOOO(member, d) || d < historyStart {
				continue
			}

			hist.workingDates = append(hist.workingDates, d)
			if wasSheriffing {
				hist.sheriffingDates = append(hist.sheriffingDates, d)
			}
		}
	}
	return hist
}

func makePillbox(members []rotang.Member, previous []rotang.ShiftEntry, start time.Time, shiftsToSchedule int, shiftDays int) (assignments []rotang.Member) {
	today := toChromeDate(start)
	historyDays := ChromeDate(len(members) * 2 * shiftDays) // TODO weekends
	historyStart := today - historyDays

	// Transform members into a structure that is easier for this algorithm to
	// process.
	var histories []MemberHistory
	for _, member := range members {
		histories = append(histories, makeMemberHistory(member, previous, historyStart))
	}

	var minSheriffingDayRatio float64
	for i := 0; i < shiftsToSchedule; i++ {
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

		// Break ties by recency.
		sort.Sort(byRecent(candidates))
		for x := 1; x < len(candidates); x++ {
			if len(candidates[x].sheriffingDates) == 0 || candidates[x].lastSheriffDate() > candidates[x-1].lastSheriffDate() {
				candidates = candidates[:x]
				break
			}
		}

		// Choose randomly among equally good candidates to avoid alphabetic
		// effects.
		winner := candidates[rand.Int()%len(candidates)].member

		assignments = append(assignments, winner)

		for d := 0; d < shiftDays; d++ {
			today++
			for hi := 0; hi < len(histories); hi++ {
				histories[hi].tick(winner.Email, today, historyDays)
			}
		}
	}
	return assignments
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
