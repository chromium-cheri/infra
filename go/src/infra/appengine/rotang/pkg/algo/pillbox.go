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
	return MakeShifts(sc, start, HandleShiftMembers(sc, members), shiftsToSchedule), nil
}

type MemberHistory struct {
  member rotang.Member
  sheriffingDates []int
  workingDates []int
}

func makeMemberHistory(member rotang.Member) (hist MemberHistory) {
  hist.member = member
  hist.sheriffingDates = append(hist.sheriffingDates, TODO)
  hist.workingDates = append(hist.workingDates, TODO)
}

func makePillbox(members []rotang.Member, previous []rotang.ShiftEntry) (assignments []rotang.Member) {
  // Transform members into a structure that is easier for this algorithm to
  // process.
	var histories []MemberHistory
  for _, member := range members {
    histories = append(histories, makeMemberHistory(member))
  }

	var minSheriffingDayRatio float32
  for i := 0; i < (scheduleRounds * len(members)); i++ {
    today := startDate + i

    minSheriffingDayRatio = 1
    for _, history := range histories {
      minSheriffingDayRatio = math.Min(minSheriffingDayRatio, history.sheriffingDayRatio())
    }

    var candidates []MemberHistory
    for _, history := range histories {
      if history.sheriffingDayRatio() == minSheriffingDayRatio {
        candidates = append(candidates, history)
      }
    }
    winner := candidates[rand.Int() % len(candidates)].member

    assignments = append(assignments, winner)

    for _, history := range histories {
      history.tick(winner, today, historyDays)
    }
  }
}

func (m *MemberHistory) sheriffingDayRatio() float32 {
  return float32(len(m.sheriffingDates)) / float32(len(m.workingDates))
}

func (m *MemberHistory) tick(winner *rotang.Member, today int, historyDays int) {
  startDate := today - historyDays

  var newWorkingDates []int
  for _, d := range m.workingDates {
    if d > startDate {
      newWorkingDates = append(newWorkingDates, d)
    }
  }
  newWorkingDates = append(m.workingDates, today)
  m.workingDates = newWorkingDates

  var newSheriffingDates []int
  for _, d := range m.sheriffingDates {
    if d > startDate {
      newSheriffingDates = append(newSheriffingDates, d)
    }
  }
  if m.member == winner {
    newSheriffingDates = append(m.sheriffingDates, today)
  }
  m.sheriffingDates = newSheriffingDates
}

// Name returns the name of this Generator.
func (r *Pillbox) Name() string {
	return "Pillbox"
}
