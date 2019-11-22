package algo

import (
	"testing"
	"time"

	"infra/appengine/rotang"

	"github.com/kylelemons/godebug/pretty"
)

func TestWeekendModify(t *testing.T) {

	// A MTV Time monday.
	baseTime := time.Date(2006, 7, 31, 0, 0, 0, 0, mtvTime)

	tests := []struct {
		name   string
		fail   bool
		cfg    *rotang.ShiftConfig
		shifts []rotang.ShiftEntry
		want   []rotang.ShiftEntry
	}{{
		name: "No Skip",
		cfg: &rotang.ShiftConfig{
			StartTime: baseTime,
			TZ:        *mtvTime,
			Length:    2,
			Shifts: []rotang.Shift{
				{
					Name:     "MTV Shift",
					Duration: 24 * time.Hour,
				},
			},
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: baseTime,
				EndTime:   baseTime.Add(5 * fullDay),
			}, {
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(12 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: baseTime,
				EndTime:   baseTime.Add(5 * fullDay),
			}, {
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(12 * fullDay),
			},
		},
	}, {
		name: "2 days split weekend",
		cfg: &rotang.ShiftConfig{
			StartTime: baseTime,
			TZ:        *mtvTime,
			Length:    2,
			Shifts: []rotang.Shift{
				{
					Name:     "MTV Shift",
					Duration: 24 * time.Hour,
				},
			},
		},
		shifts: []rotang.ShiftEntry{
			{
				// Monday, Tuesday
				StartTime: baseTime,
				EndTime:   baseTime.Add(2 * fullDay),
			}, {
				// Wednesday, Thursday
				StartTime: baseTime.Add(2 * fullDay),
				EndTime:   baseTime.Add(4 * fullDay),
			}, {
				// Friday, Saturday
				StartTime: baseTime.Add(4 * fullDay),
				EndTime:   baseTime.Add(6 * fullDay),
			}, {
				// Sunday, Monday
				StartTime: baseTime.Add(6 * fullDay),
				EndTime:   baseTime.Add(8 * fullDay),
			}, {
				// Tuesday, Wednesday
				StartTime: baseTime.Add(8 * fullDay),
				EndTime:   baseTime.Add(10 * fullDay),
			}, {
				// Thursday, Friday
				StartTime: baseTime.Add(10 * fullDay),
				EndTime:   baseTime.Add(12 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				// Monday, Tuesday
				StartTime: baseTime,
				EndTime:   baseTime.Add(2 * fullDay),
			}, {
				// Wednesday, Thursday
				StartTime: baseTime.Add(2 * fullDay),
				EndTime:   baseTime.Add(4 * fullDay),
			}, {
				// Friday
				StartTime: baseTime.Add(4 * fullDay),
				EndTime:   baseTime.Add(5 * fullDay),
			}, {
				// Monday
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(8 * fullDay),
			},
			{
				// Tuesday, Wednesday
				StartTime: baseTime.Add(8 * fullDay),
				EndTime:   baseTime.Add(10 * fullDay),
			}, {
				// Thursday, Friday
				StartTime: baseTime.Add(10 * fullDay),
				EndTime:   baseTime.Add(12 * fullDay),
			}, {
				// Monday, Tuesday
				StartTime: baseTime.Add(14 * fullDay),
				EndTime:   baseTime.Add(16 * fullDay),
			},
		},
	}, {
		name: "shift starts on Saturday",
		cfg: &rotang.ShiftConfig{
			StartTime: baseTime,
			TZ:        *mtvTime,
			Length:    2,
			Shifts: []rotang.Shift{
				{
					Name:     "MTV Shift",
					Duration: 24 * time.Hour,
				},
			},
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(5 * fullDay),
				EndTime:   baseTime.Add(7 * fullDay),
			}, {
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(9 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(9 * fullDay),
			}, {
				StartTime: baseTime.Add(9 * fullDay),
				EndTime:   baseTime.Add(11 * fullDay),
			},
		},
	}, {
		name: "shift starts on Sunday",
		cfg: &rotang.ShiftConfig{
			StartTime: baseTime,
			TZ:        *mtvTime,
			Length:    2,
			Shifts: []rotang.Shift{
				{
					Name:     "MTV Shift",
					Duration: 24 * time.Hour,
				},
			},
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(6 * fullDay),
				EndTime:   baseTime.Add(8 * fullDay),
			}, {
				StartTime: baseTime.Add(8 * fullDay),
				EndTime:   baseTime.Add(10 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(9 * fullDay),
			}, {
				StartTime: baseTime.Add(9 * fullDay),
				EndTime:   baseTime.Add(11 * fullDay),
			},
		},
	}, {
		name: "split last shift",
		cfg: &rotang.ShiftConfig{
			StartTime: baseTime,
			TZ:        *mtvTime,
			Length:    2,
			Shifts: []rotang.Shift{
				{
					Name:     "MTV Shift",
					Duration: 24 * time.Hour,
				},
			},
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(4 * fullDay),
				EndTime:   baseTime.Add(6 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: baseTime.Add(4 * fullDay),
				EndTime:   baseTime.Add(5 * fullDay),
			}, {
				StartTime: baseTime.Add(7 * fullDay),
				EndTime:   baseTime.Add(8 * fullDay),
			},
		},
	},
	}

	ws := NewWeekendSkip()

	for _, tst := range tests {
		shifts, err := ws.Modify(tst.cfg, tst.shifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Modify(cfg, shifts) = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}

		for i := range shifts {
			shifts[i].StartTime, shifts[i].EndTime = shifts[i].StartTime.In(mtvTime), shifts[i].EndTime.In(mtvTime)
		}

		if diff := pretty.Compare(tst.want, shifts); diff != "" {
			t.Errorf("%s: Modify(cfg, shifts) differ -want +got, %s", tst.name, diff)
		}
	}
}
