package algo

import (
	"fmt"
	"testing"
	"time"

	"infra/appengine/rotang"

	"github.com/kylelemons/godebug/pretty"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func checkWeekend(t *testing.T, ss []rotang.ShiftEntry) error {
	t.Helper()
	for i, s := range ss {
		switch {
		case s.StartTime.Weekday() == time.Saturday:
			return status.Errorf(codes.Internal, "shift, Start: %v, End: %v, StartTime on a Saturday", s.StartTime, s.EndTime)
		case s.StartTime.Weekday() == time.Sunday:
			return status.Errorf(codes.Internal, "shift, Start: %v, End: %v, StartTime on a Sunday", s.StartTime, s.EndTime)
		case s.EndTime.Weekday() == time.Sunday:
			return status.Errorf(codes.Internal, "shift, Start: %v, End: %v, EndTime on a Saturday", s.StartTime, s.EndTime)
		case s.EndTime.Weekday() == time.Monday:
			if i > 0 {
				t.Logf("Previous start/end: %v/%v", ss[i-1].StartTime.In(mtvTime), ss[i-1].EndTime.In(mtvTime))
			}
			if i+1 < len(ss) {
				t.Logf("Following start/end: %v/%v", ss[i+1].StartTime.In(mtvTime), ss[i+1].EndTime.In(mtvTime))
			}
			return status.Errorf(codes.Internal, "shift, Start: %v, End: %v, EndTime on a Monday", s.StartTime.In(mtvTime), s.EndTime.In(mtvTime))
		case s.EndTime.Sub(s.StartTime)%fullDay != 0:
			t.Logf("shift, Start: %v, End: %v, Not a full day: %v", s.StartTime.In(mtvTime), s.EndTime.In(mtvTime), s.EndTime.Sub(s.StartTime))
		default:
			if s.StartTime.In(mtvTime).Year() == 2019 && s.StartTime.In(mtvTime).Day() == 5 && s.StartTime.In(mtvTime).Month() == 11 {
				t.Log("Here is the date, s/e:", s.StartTime.In(mtvTime), s.EndTime.In(mtvTime), "i:", i)
				if i > 0 {
					t.Log("Previous shift, s/e:", ss[i-1].StartTime.In(mtvTime), ss[i-1].EndTime.In(mtvTime))
				}
			}
			if i > 0 {
				prevShift := ss[i-1]
				if !prevShift.EndTime.Equal(s.StartTime) {
					//t.Logf("In a split: %v/%v duration: %v", prevShift.EndTime.In(mtvTime), s.StartTime.In(mtvTime), s.StartTime.Sub(prevShift.EndTime))
					// In a split.
					if s.StartTime.Weekday() != time.Monday {
						return status.Errorf(codes.Internal, "split shift, Start: %v, End: %v, StartTime not a Monday, day: %s", s.StartTime.In(mtvTime), s.EndTime.In(mtvTime), s.StartTime.Weekday())
					}
					continue
				}
				//t.Logf("Not in a split")
			}

		}
	}
	return nil
}

func checkSplit(t *testing.T, ss []rotang.ShiftEntry) error {
	t.Helper()
	for _, s := range ss {
		if s.EndTime.Sub(s.StartTime) != fullDay {
			sz, _ := s.StartTime.In(mtvTime).Zone()
			ez, _ := s.EndTime.In(mtvTime).Zone()
			switch {
			case (sz == "PST" || ez == "PST") && s.EndTime.Sub(s.StartTime) == 25*time.Hour:
				return nil
			case (sz == "PDT" || ez == "PDT") && s.EndTime.Sub(s.StartTime) == 23*time.Hour:
				return nil
			}

			return status.Errorf(codes.Internal, "shift: %v Start: %v, End: %v, Duration: %v not full day", s, s.StartTime, s.EndTime, s.EndTime.Sub(s.StartTime))
		}
	}
	return nil
}

func TestHandleDSTwithModifier(t *testing.T) {
	timeFormat := "2006-01-02 15:04:05 -0700 MST"

	baseTime, err := time.Parse(timeFormat, "2019-10-28 00:00:00 -0700 PDT")
	if err != nil {
		t.Fatalf("time.Parse(\"2006-01-02T15:05:05.000-07:00\", \"2019-10-28 00:00:00 -0700 PDT\") failed: %v", err)
	}

	pstPDT, err := time.Parse(timeFormat, "2020-03-02 00:00:00 -0800 PST")
	if err != nil {
		t.Fatalf("time.Parse(\"2006-01-02T15:05:05.000-07:00\", \"2019-03-02 00:00:00 -0800 PST\") failed: %v", err)
	}

	t.Logf("baseTime: %v", baseTime)

	tests := []struct {
		name      string
		fail      bool
		schedule  int
		generator string
		shifts    []rotang.ShiftEntry
		modifiers []string
		want      [][2]string
	}{
		{
			name:     "PDT -> PST",
			schedule: 10,
			shifts: []rotang.ShiftEntry{
				{
					StartTime: baseTime,
					EndTime:   baseTime.Add(2 * fullDay),
				},
			},
			modifiers: []string{"WeekendSkip"},
			generator: "TZRecent",
			want: [][2]string{
				{"2019-10-30 00:00:00 -0700 PDT", "2019-11-01 00:00:00 -0700 PDT"},
				{"2019-11-01 00:00:00 -0700 PDT", "2019-11-02 00:00:00 -0700 PDT"},
				{"2019-11-04 00:00:00 -0800 PST", "2019-11-05 00:00:00 -0800 PST"},
				{"2019-11-05 00:00:00 -0800 PST", "2019-11-07 00:00:00 -0800 PST"},
				{"2019-11-07 00:00:00 -0800 PST", "2019-11-09 00:00:00 -0800 PST"},
				{"2019-11-11 00:00:00 -0800 PST", "2019-11-13 00:00:00 -0800 PST"},
				{"2019-11-13 00:00:00 -0800 PST", "2019-11-15 00:00:00 -0800 PST"},
				{"2019-11-15 00:00:00 -0800 PST", "2019-11-16 00:00:00 -0800 PST"},
				{"2019-11-18 00:00:00 -0800 PST", "2019-11-19 00:00:00 -0800 PST"},
				{"2019-11-19 00:00:00 -0800 PST", "2019-11-21 00:00:00 -0800 PST"},
				{"2019-11-21 00:00:00 -0800 PST", "2019-11-23 00:00:00 -0800 PST"},
				{"2019-11-25 00:00:00 -0800 PST", "2019-11-27 00:00:00 -0800 PST"},
			},
		}, {
			name:      "PST -> PDT",
			schedule:  10,
			generator: "TZRecent",
			modifiers: []string{"WeekendSkip"},
			shifts: []rotang.ShiftEntry{
				{
					StartTime: pstPDT,
					EndTime:   pstPDT.Add(2 * fullDay),
				},
			},
			want: [][2]string{
				{"2020-03-04 00:00:00 -0800 PST", "2020-03-06 00:00:00 -0800 PST"},
				{"2020-03-06 00:00:00 -0800 PST", "2020-03-07 00:00:00 -0800 PST"},
				{"2020-03-09 00:00:00 -0700 PDT", "2020-03-10 00:00:00 -0700 PDT"},
				{"2020-03-10 00:00:00 -0700 PDT", "2020-03-12 00:00:00 -0700 PDT"},
				{"2020-03-12 00:00:00 -0700 PDT", "2020-03-14 00:00:00 -0700 PDT"},
				{"2020-03-16 00:00:00 -0700 PDT", "2020-03-18 00:00:00 -0700 PDT"},
				{"2020-03-18 00:00:00 -0700 PDT", "2020-03-20 00:00:00 -0700 PDT"},
				{"2020-03-20 00:00:00 -0700 PDT", "2020-03-21 00:00:00 -0700 PDT"},
				{"2020-03-23 00:00:00 -0700 PDT", "2020-03-24 00:00:00 -0700 PDT"},
				{"2020-03-24 00:00:00 -0700 PDT", "2020-03-26 00:00:00 -0700 PDT"},
				{"2020-03-26 00:00:00 -0700 PDT", "2020-03-28 00:00:00 -0700 PDT"},
				{"2020-03-30 00:00:00 -0700 PDT", "2020-04-01 00:00:00 -0700 PDT"},
			},
		}}

	cfg := rotang.Configuration{
		Config: rotang.Config{
			Description: "Test",
			Name:        "test rota",
			Shifts: rotang.ShiftConfig{
				StartTime:    baseTime,
				ShiftMembers: 1,
				Length:       2,
				Shifts: []rotang.Shift{
					{
						Name:     "MTV Shift",
						Duration: 24 * time.Hour,
					},
				},
				TZ: *mtvTime,
			},
		},
		Members: []rotang.ShiftMember{
			{
				Email:     "mtv@oncall.com",
				ShiftName: "MTV Shift",
			},
		},
	}

	memberPool := []rotang.Member{
		{
			Email: "mtv1@oncall.com",
		},
	}

	// Sort out the generators.
	gs := New()
	gs.Register(NewLegacy())
	gs.Register(NewFair())
	gs.Register(NewRandomGen())
	gs.Register(NewTZFair())
	gs.Register(NewRecent())
	gs.Register(NewTZRecent())

	// And the modifiers.
	gs.RegisterModifier(NewWeekendSkip())
	gs.RegisterModifier(NewSplitShift())

L1:
	for _, tst := range tests {
		var modifiers []rotang.ShiftModifier
		for _, m := range tst.modifiers {
			m, err := gs.FetchModifier(m)
			if err != nil {
				t.Errorf("%s: FetchModifier(%q) failed: %v", tst.name, m, err)
				continue L1
			}
			modifiers = append(modifiers, m)
		}
		g, err := gs.Fetch(tst.generator)
		if err != nil {
			t.Errorf("%s: Fetch(%q) failed: %v", tst.name, tst.generator, err)
			continue
		}

		shifts, err := g.Generate(&cfg, baseTime, tst.shifts, memberPool, tst.schedule)
		if err != nil {
			t.Errorf("%s: Generate(_, %v, _, _) failed: %v", tst.name, baseTime, err)
			continue
		}

		for _, m := range modifiers {
			if shifts, err = m.Modify(&cfg.Config.Shifts, shifts); err != nil {
				t.Errorf("%s: Modify(_, _) failed: %v", tst.name, err)
				continue L1
			}
		}

		var got [][2]string
		for _, shift := range shifts {
			got = append(got, [2]string{fmt.Sprint(shift.StartTime.In(mtvTime)), fmt.Sprint(shift.EndTime.In(mtvTime))})
		}
		if diff := pretty.Compare(tst.want, got); diff != "" {
			t.Errorf("%s: MakesShifts(_, %q, _, %d) differ -want +got\n%s", tst.name, baseTime, tst.schedule, diff)
		}
	}
}

/*
func TestWeekendSkipDST(t *testing.T) {
	timeFormat := "2006-01-02 15:04:05 -0700 MST"

	baseTime, err := time.Parse("2006-01-02T15:05:05.000-07:00", "2018-09-28T00:00:00.000-07:00")
	if err != nil {
		t.Fatalf("time.Parse(\"2006-01-02T15:05:05.000-07:00\", \"2018-09-28T00:00:00.000-07:00\") failed: %v", err)
	}

	t.Logf("baseTime: %v", baseTime)

	tests := []struct {
		name      string
		fail      bool
		schedule  int
		start     string
		checkFunc func(*testing.T, []rotang.ShiftEntry) error
	}{
		{
			name:     "PDT -> PST",
			start:    "2019-10-28 00:00:00 -0700 PDT",
			schedule: 10,
		}, {
			name:     "PST -> PDT",
			start:    "2020-03-02 00:00:00 -0800 PST",
			schedule: 10,
		}}

	cfg := rotang.Configuration{
		Config: rotang.Config{
			Description: "Test",
			Name:        "test rota",
			Shifts: rotang.ShiftConfig{
				StartTime:    baseTime,
				ShiftMembers: 1,
				Length:       2,
				Shifts: []rotang.Shift{
					{
						Name:     "MTV Shift",
						Duration: 24 * time.Hour,
					},
				},
			},
		},
		Members: []rotang.ShiftMember{
			{
				Email:     "mtv@oncall.com",
				ShiftName: "MTV Shift",
			},
		},
	}

	memberPool := []rotang.Member{
		{
			Email: "mtv1@oncall.com",
		},
	}

	// Sort out the generators.
	gs := New()
	gs.Register(NewLegacy())
	gs.Register(NewFair())
	gs.Register(NewRandomGen())
	gs.Register(NewTZFair())
	gs.Register(NewRecent())
	gs.Register(NewTZRecent())

	// And the modifiers.
	gs.RegisterModifier(NewWeekendSkip())
	gs.RegisterModifier(NewSplitShift())

	for _, tst := range tests {
		startTime, err := time.Parse(timeFormat, tst.start)
		if err != nil {
			t.Errorf("%s: time.Parse(%q, %q) failed: %v", tst.name, timeFormat, tst.start, err)
			continue
		}

		shifts, err := MakeShifts(&cfg, startTime, HandleShiftMembers(&cfg, memberPool), tst.schedule)
		if err != nil {
			t.Errorf("%s: MakeShifts(_, %v, _, _) failed: %v", tst.name, startTime, err)
			continue
		}
		var got [][2]string
		for _, shift := range shifts {
			got = append(got, [2]string{fmt.Sprint(shift.StartTime), fmt.Sprint(shift.EndTime)})
		}
		if diff := pretty.Compare(tst.want, got); diff != "" {
			t.Errorf("%s: MakesShifts(_, %q, _, %d) differ -want +got\n%s", tst.name, startTime, tst.schedule, diff)
		}
	}
}
*/

func TestMultiModify(t *testing.T) {
	pstToPDT, err := time.Parse("2006-01-02 15:04:05 -0700 MST", "2020-03-02 00:00:00 -0800 PST")
	if err != nil {
		t.Fatalf("time.Parse(\"2006-01-02 15:04:05 -0700 MST\", \"2020-03-02 00:00:00 -0800 PST\") failed: %v", err)
	}
	last, err := time.Parse("2006-01-02 15:04 MST", "2019-10-28 00:00 PDT")
	if err != nil {
		t.Fatalf("time.Parse(\"2006-01-02 15:04 MST\", \"2019-10-28 00:00 PDT\") failed: %v", err)
	}

	tests := []struct {
		name             string
		fail             bool
		cfg              *rotang.Configuration
		members          string
		shifts           string
		generator        string
		modifiers        []string
		lenRange         [2]int
		shiftsToSchedule int
		checkFunc        func(*testing.T, []rotang.ShiftEntry) error
	}{{
		name: "WeekendSkip - Only",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       3,
					StartTime:    midnight,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip"},
		shiftsToSchedule: 10,
		checkFunc:        checkWeekend,
	}, {
		name: "WeekendSkip - Multiple years",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       3,
					StartTime:    midnight,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip"},
		shiftsToSchedule: 400,
		checkFunc:        checkWeekend,
	}, {
		name: "WeekendSkip - 20191028",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       3,
					StartTime:    last,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "A",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip"},
		shiftsToSchedule: 400,
		checkFunc:        checkWeekend,
	}, {
		name: "WeekendSkip and Split",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       4,
					StartTime:    midnight,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip", "SplitShift"},
		shiftsToSchedule: 10,
		checkFunc:        checkWeekend,
	}, {
		name: "SplitShift and WeekendSplit",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       5,
					StartTime:    midnight,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip", "SplitShift"},
		shiftsToSchedule: 10,
		checkFunc:        checkWeekend,
	}, {
		name: "SplitShift - Only",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					StartTime:    midnight,
					Length:       5,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip", "SplitShift"},
		shiftsToSchedule: 10,
		checkFunc:        checkSplit,
	}, {
		name: "SplitShift - Only - pstToPDT",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					StartTime:    pstToPDT,
					Length:       5,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip", "SplitShift"},
		shiftsToSchedule: 10,
		checkFunc:        checkSplit,
	}, {
		name: "WeekendSkip - Only - pstToPDT",
		cfg: &rotang.Configuration{
			Config: rotang.Config{
				Shifts: rotang.ShiftConfig{
					Length:       3,
					StartTime:    pstToPDT,
					ShiftMembers: 1,
					TZ:           *time.UTC,
					Shifts: []rotang.Shift{
						{
							Name:     "MTV All Day",
							Duration: fullDay,
						},
					},
				},
			},
		},
		lenRange:         [2]int{1, 14},
		members:          "ABCDEFGHIJK",
		shifts:           "ABCDEFGHIJK",
		generator:        "Recent",
		modifiers:        []string{"WeekendSkip"},
		shiftsToSchedule: 10,
		checkFunc:        checkWeekend,
	},
	}

	// Sort out the generators.
	gs := New()
	gs.Register(NewLegacy())
	gs.Register(NewFair())
	gs.Register(NewRandomGen())
	gs.Register(NewTZFair())
	gs.Register(NewRecent())
	gs.Register(NewTZRecent())

	// And the modifiers.
	gs.RegisterModifier(NewWeekendSkip())
	gs.RegisterModifier(NewSplitShift())

L1:
	for _, tst := range tests {
		var modifiers []rotang.ShiftModifier
		for _, m := range tst.modifiers {
			m, err := gs.FetchModifier(m)
			if err != nil {
				t.Errorf("%s: FetchModifier(%q) failed: %v", tst.name, m, err)
				continue L1
			}
			modifiers = append(modifiers, m)
		}
		g, err := gs.Fetch(tst.generator)
		if err != nil {
			t.Errorf("%s: Fetch(%q) failed: %v", tst.name, tst.generator, err)
			continue
		}
		shifts := stringToShifts(tst.shifts, "MTV All Day", tst.cfg.Config.Shifts.StartTime)
		members := stringToMembers(tst.members, mtvTime)

		tst.cfg.Members = stringToShiftMembers(tst.members, "MTV All Day")

		for i := tst.lenRange[0]; i < tst.lenRange[1]; i++ {
			tst.cfg.Config.Shifts.Length = i
			se, err := g.Generate(tst.cfg, time.Now(), shifts, members, tst.shiftsToSchedule)
			if err != nil {
				t.Errorf("%s: shiftLen: %d, Generate failed: %v", tst.name, i, err)
				continue
			}
			for _, m := range modifiers {
				if se, err = m.Modify(&tst.cfg.Config.Shifts, se); err != nil {
					t.Errorf("%s: shiftLen: %d, Modify failed: %v", tst.name, i, err)
					continue L1
				}
			}
			if err := tst.checkFunc(t, se); err != nil {
				t.Errorf("%s: shiftLen: %d checkFunc() failed: %v", tst.name, i, err)
			}
		}
	}
}
