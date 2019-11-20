// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package algo contains shared functions to be used by rotation Generators.
package algo

import (
	"fmt"
	"math/rand"
	"time"

	"infra/appengine/rotang"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var mtvTime = func() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic(err)
	}
	return loc
}()

// Generators contain the currently registered rotation Generators.
type Generators struct {
	registred     map[string]rotang.RotaGenerator
	shiftModifier map[string]rotang.ShiftModifier
}

// New creates a new Generators collection.
func New() *Generators {
	return &Generators{
		registred:     make(map[string]rotang.RotaGenerator),
		shiftModifier: make(map[string]rotang.ShiftModifier),
	}
}

// ByStart is used to sort ShiftEntries according to StartTime.
type ByStart []rotang.ShiftEntry

func (b ByStart) Less(i, j int) bool {
	return b[i].StartTime.Before(b[j].StartTime)
}

func (b ByStart) Len() int {
	return len(b)
}

func (b ByStart) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

// Register registers a new rota generator algorithm.
// If another algorithm already exist with the same Name it's overwritten.
func (a *Generators) Register(algo rotang.RotaGenerator) {
	a.registred[algo.Name()] = algo
}

// RegisterModifier registers a new shift modifier.
func (a *Generators) RegisterModifier(modifier rotang.ShiftModifier) {
	a.shiftModifier[modifier.Name()] = modifier
}

// Fetch fetches the specified generator.
func (a *Generators) Fetch(name string) (rotang.RotaGenerator, error) {
	gen, ok := a.registred[name]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "algorithm: %q not found", name)
	}
	return gen, nil
}

// FetchModifier fetches the specified modifier.
func (a *Generators) FetchModifier(name string) (rotang.ShiftModifier, error) {
	mod, ok := a.shiftModifier[name]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "modifier: %q not found", name)
	}
	return mod, nil
}

// List returns a list of all registered Generators.
func (a *Generators) List() []string {
	var res []string
	for k := range a.registred {
		res = append(res, k)
	}
	return res
}

// ListModifiers returns a list of all registered Generators.
func (a *Generators) ListModifiers() []string {
	var res []string
	for k := range a.shiftModifier {
		res = append(res, k)
	}
	return res
}

const fullDay = 24 * time.Hour

// ShiftStartEnd provides Start and End times for shifts.
// RotaNG shift times consider MTV time DST.
func ShiftStartEnd(start time.Time, shiftNumber, shiftIdx int, sc *rotang.ShiftConfig) (time.Time, time.Time) {
	sh, sm, _ := sc.StartTime.In(time.UTC).Clock()
	shiftStart := time.Date(start.Year(), start.Month(), start.Day(), sh, sm, 0, 0, time.UTC)
	shiftStart = shiftStart.Add(time.Duration(shiftNumber) * time.Duration(sc.Length+sc.Skip) * fullDay)

	/*	zone, _ := shiftStart.In(mtvTime).Zone()
		switch {
		case zone == "PST":
			shiftStart = shiftStart.Add(1 * time.Hour)
		default:
		}
		for i := 0; i < shiftIdx; i++ {
			shiftStart = shiftStart.Add(sc.Shifts[i].Duration)
		}
		shiftEnd := shiftStart.Add(time.Duration(sc.Length) * fullDay)
		sz, _ := shiftStart.In(mtvTime).Zone()
		ez, _ := shiftEnd.In(mtvTime).Zone()
		if sz != ez {
			switch ez {
			case "PST":
				shiftEnd = shiftEnd.Add(1 * time.Hour)
			case "PDT":
				shiftEnd = shiftEnd.Add(-1 * time.Hour)
			default:
			}
		}
	*/
	for i := 0; i < shiftIdx; i++ {
		shiftStart = shiftStart.Add(sc.Shifts[i].Duration)
	}
	shiftEnd := shiftStart.Add(time.Duration(sc.Length) * fullDay)
	shiftStart, shiftEnd = handleDST(sc, shiftStart, shiftEnd)
	// Account for split shift users.
	//shiftEnd = shiftEnd.Add(sc.Shifts[shiftIdx].Duration - fullDay)

	return shiftStart.In(start.Location()), shiftEnd.In(start.Location())
}

/*
func handleDST(sc *rotang.ShiftConfig, start, end time.Time) (time.Time, time.Time) {
	// What I want this to do.
	// - Walk through all the options an apply fix only if all options have been tested.
	shiftStart := sc.StartTime.In(mtvTime)
	fixStart, fixEnd := true, true
	sH, sM, _ := start.In(mtvTime).Clock()
	eH, eM, _ := end.In(mtvTime).Clock()
	shiftDuration := sc.Shifts[0].Duration
	for shiftIdx := 0; shiftIdx < len(sc.Shifts); shiftIdx++ {
		shiftStart = shiftStart.Add(sc.Shifts[shiftIdx].Duration)
		cH, cM, _ := shiftStart.Clock()

		if sH == cH && sM == cM {
			fixStart = false
			if eH == cH && eM == cM {
				fixEnd = false
			}
			fmt.Println("Shifts:", sc.Shifts)
			fmt.Println("Le time:", sc.Shifts[shiftIdx].Name, "duration:", sc.Shifts[shiftIdx].Duration)
			shiftDuration = sc.Shifts[shiftIdx].Duration
			break
		}
	}
	if fixStart {
		fmt.Println("borked StartTime:", start)
		startZone, _ := start.In(mtvTime).Zone()
		if startZone == "PST" {
			start = start.Add(1 * time.Hour)
		}
	}
	if fixEnd {
		fmt.Println("borked EndTime:", start)
		endZone, _ := end.In(mtvTime).Zone()
		if endZone == "PST" {
			end = end.Add(1 * time.Hour)
		}
	}
	fmt.Println("shiftDuration:", shiftDuration, "end:", end.In(mtvTime), "after:", end.Add(shiftDuration-fullDay).In(mtvTime))

	return start, end.Add(shiftDuration - fullDay)
}
*/

func handleDST(sc *rotang.ShiftConfig, start, end time.Time) (time.Time, time.Time) {
	// Build the sets.
	startSet, endSet := make(map[[2]int]int), make(map[[2]int]struct{})
	shiftStart := sc.StartTime.In(mtvTime)
	for i := 0; i < len(sc.Shifts); i++ {
		cH, cM, _ := shiftStart.Clock()
		startSet[[2]int{cH, cM}] = i
		eH, eM, _ := shiftStart.Add(sc.Shifts[i].Duration - fullDay).Clock()
		endSet[[2]int{eH, eM}] = struct{}{}
		shiftStart = shiftStart.Add(sc.Shifts[i].Duration)

	}
	sH, sM, _ := start.In(mtvTime).Clock()
	fmt.Println("start Trying sH/sM:", sH, sM, "startSet:", startSet)
	idx, ok := startSet[[2]int{sH, sM}]
	if !ok {
		fmt.Println("Before Start sH/sM:", sH, sM, "no match in startSet:", startSet)
		startZone, _ := start.In(mtvTime).Zone()
		switch startZone {
		case "PST":
			start = start.Add(1 * time.Hour)
			fmt.Println("PST adding an hour to start before/after:", start.Add(-1*time.Hour), start)
			//case "PDT":
			//	start = start.Add(-1 * time.Hour)
		case "PDT":
			start = start.Add(-1 * time.Hour)
			fmt.Println("PDT subtracting an hour to start before/after:", start.Add(1*time.Hour), start)
		}
		sH, sM, _ = start.In(mtvTime).Clock()
		if idx, ok = startSet[[2]int{sH, sM}]; !ok {
			fmt.Println("After Start sH/sM:", sH, sM, "no match in startSet:", startSet)
			return start, end
		}
	}
	eH, eM, _ := end.In(mtvTime).Clock()
	fmt.Println("end Trying eH/eM:", eH, eM, "startSet:", startSet)
	if _, ok = startSet[[2]int{eH, eM}]; !ok {
		fmt.Println("Before End eH/eM:", eH, eM, "no match in startSet:", startSet)
		endZone, _ := end.In(mtvTime).Zone()
		switch endZone {
		case "PST":
			end = end.Add(1 * time.Hour)
		case "PDT":
			end = end.Add(-1 * time.Hour)
		}
		eH, eM, _ = end.In(mtvTime).Clock()
		if _, ok = startSet[[2]int{eH, eM}]; !ok {
			fmt.Println("After End eH/eM:", eH, eM, "no match in startSet:", startSet)
			fmt.Println("End Le shit!")
		}
	}
	return start, end.Add(sc.Shifts[idx].Duration - fullDay)
}

// PersonalOutage checks the users OOO entries before scheduling a rotation.
func PersonalOutage(shiftStart time.Time, shiftDays int, shiftDuration time.Duration, member rotang.Member) bool {
	for _, outage := range member.OOO {
		for i := 0; i < shiftDays; i++ {
			todayStart := shiftStart.Add(time.Duration(i) * fullDay)
			todayEnd := todayStart.Add(shiftDuration)
			outageEnd := outage.Start.Add(outage.Duration)
			if todayStart.Before(outageEnd) && (todayEnd.After(outage.Start) || todayEnd.Equal(outage.Start)) {
				return true
			}
		}
	}
	return false
}

// HandleShiftEntries is a helper function to split up a slice of ShiftEntries into a slice for each
// configured shift.
func HandleShiftEntries(sc *rotang.Configuration, shifts []rotang.ShiftEntry) [][]rotang.ShiftEntry {
	shiftMap := make(map[string][]rotang.ShiftEntry)
	for _, se := range shifts {
		shiftMap[se.Name] = append(shiftMap[se.Name], se)
	}
	var res [][]rotang.ShiftEntry
	for _, s := range sc.Config.Shifts.Shifts {
		res = append(res, shiftMap[s.Name])

	}
	return res
}

// HandleShiftMembers builds a slice of shiftmembers for each shift defined in the rotation
// Configuration. Members not in any shift will not be scheduled for oncall rotation.
// This is the format MakeShifts use for membersByShift.
func HandleShiftMembers(sc *rotang.Configuration, cm []rotang.Member) [][]rotang.Member {
	shiftMap := make(map[string][]rotang.Member)
	emailToShift := make(map[string]string)
	for _, sm := range sc.Members {
		emailToShift[sm.Email] = sm.ShiftName
	}
	for _, m := range cm {
		shiftMap[emailToShift[m.Email]] = append(shiftMap[emailToShift[m.Email]], m)
	}
	var res [][]rotang.Member
	for _, s := range sc.Config.Shifts.Shifts {
		res = append(res, shiftMap[s.Name])
	}
	return res
}

// MakeShifts takes a rota configuration and a slice of members. It generates the specified number of
// ShiftEntries using the provided members in order. If the number of shifts to generate is larger than the
// provided list of members the members assigned repeat. The function handles PersonalOutages, skip shifts
// and split shifts.
//
// Eg. Members ["A", "B", "C", "D"] with shiftsToSchedule == 8 -> []rotang.ShiftEntry{"A", "B", "C", "D"}
func MakeShifts(sc *rotang.Configuration, start time.Time, membersByShift [][]rotang.Member, shiftsToSchedule int) []rotang.ShiftEntry {
	// TODO(olakar): Un-encrypt this function.
	var res []rotang.ShiftEntry
	perShiftIdx := make([]int, len(sc.Config.Shifts.Shifts))
	for i := 0; i < shiftsToSchedule; i++ {
		for shiftIdx, shift := range sc.Config.Shifts.Shifts {
			shiftStart, shiftEnd := ShiftStartEnd(start, i, shiftIdx, &sc.Config.Shifts)
			se := rotang.ShiftEntry{
				Name:      shift.Name,
				StartTime: shiftStart,
				EndTime:   shiftEnd,
			}
			if len(membersByShift[shiftIdx]) == 0 {
				res = append(res, se)
				continue
			}
			// With idx: 2 {"A", "B", "C", "D", "E", "F"} -> {"C", "D", "E", "F", "A", "B"}
			shiftMembers := make([]rotang.Member, len(membersByShift[shiftIdx]))
			copy(shiftMembers, membersByShift[shiftIdx])
			shiftMembers = append(shiftMembers[perShiftIdx[shiftIdx]%len(shiftMembers):], shiftMembers[:perShiftIdx[shiftIdx]%len(shiftMembers)]...)
			for oncallIdx := 0; oncallIdx < sc.Config.Shifts.ShiftMembers && len(shiftMembers) > 0; {
				propMember := shiftMembers[0]
				shiftMembers = shiftMembers[1:]
				if PersonalOutage(shiftStart, sc.Config.Shifts.Length, sc.Config.Shifts.Shifts[shiftIdx].Duration, propMember) {
					perShiftIdx[shiftIdx]++
					continue
				}
				se.OnCall = append(se.OnCall, rotang.ShiftMember{
					Email:     propMember.Email,
					ShiftName: shift.Name,
				})
				perShiftIdx[shiftIdx]++
				oncallIdx++
			}
			res = append(res, se)
		}
	}
	return res
}

// Random arranges a slice of members randomly.
func Random(m []rotang.Member) {
	for i := range m {
		swapDest := rand.Int() % len(m)
		m[i], m[swapDest] = m[swapDest], m[i]
	}
}

func tzOffsetHrs(loc time.Location) float32 {
	_, offsetSecs := time.Now().In(&loc).Zone()
	offsetHrs := float32(offsetSecs) / float32(60*60)
	if offsetHrs < 0 {
		offsetHrs += 24
	}
	return offsetHrs
}

const (
	// EmeaRegion identifies Europe, the Middle East, and Africa.
	EmeaRegion = "EMEA"

	// ApacRegion identifies Asia and the Pacific.
	ApacRegion = "APAC"

	// AmerWestRegion identifies the west coast of America.
	AmerWestRegion = "AMER-WEST"

	// AmerEastRegion identifies the east coast of America.
	AmerEastRegion = "AMER-EAST"
)

// TimezoneGroup returns the name of the business region for the given timezone.
func TimezoneGroup(loc time.Location) string {
	offsetHrs := tzOffsetHrs(loc)
	if offsetHrs < 8 {
		return EmeaRegion
	} else if offsetHrs < 16 {
		return ApacRegion
	} else if offsetHrs < 18 {
		return AmerWestRegion
	} else {
		return AmerEastRegion
	}
}
