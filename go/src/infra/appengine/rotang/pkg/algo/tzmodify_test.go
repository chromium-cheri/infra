package algo

import (
	"infra/appengine/rotang"
	"testing"
	"time"

	"github.com/kylelemons/godebug/pretty"
)

func TestTZModify(t *testing.T) {

	// PST -> PDT happens 11 of March..
	pstPDT := time.Date(2019, 3, 4, 0, 0, 0, 0, mtvTime)
	// PDT -> PST happens 4 of November.
	pdtPST := time.Date(2019, 10, 28, 0, 0, 0, 0, mtvTime)
	// No daylight time change.
	noChange := time.Date(2019, 4, 16, 0, 0, 0, 0, mtvTime)

	tests := []struct {
		name   string
		fail   bool
		cfg    *rotang.ShiftConfig
		shifts []rotang.ShiftEntry
		want   []rotang.ShiftEntry
	}{{
		name: "PST -> PDT",
		cfg: &rotang.ShiftConfig{
			TZ:        *mtvTime,
			StartTime: pstPDT,
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: pstPDT,
				EndTime:   pstPDT.Add(5 * fullDay),
			}, {
				StartTime: pstPDT.Add(7 * fullDay),
				EndTime:   pstPDT.Add(12 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: pstPDT,
				EndTime:   pstPDT.Add(5*fullDay - 1*time.Hour),
			}, {
				StartTime: pstPDT.Add(7*fullDay - 1*time.Hour),
				EndTime:   pstPDT.Add(12*fullDay - 1*time.Hour),
			},
		},
	}, {
		name: "PDT -> PST",
		cfg: &rotang.ShiftConfig{
			TZ:        *mtvTime,
			StartTime: pdtPST,
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: pdtPST,
				EndTime:   pdtPST.Add(5 * fullDay),
			}, {
				StartTime: pdtPST.Add(7 * fullDay),
				EndTime:   pdtPST.Add(12 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: pdtPST,
				EndTime:   pdtPST.Add(5*fullDay + 1*time.Hour),
			}, {
				StartTime: pdtPST.Add(7*fullDay + 1*time.Hour),
				EndTime:   pdtPST.Add(12*fullDay + 1*time.Hour),
			},
		},
	}, {
		name: "No change during this time",
		cfg: &rotang.ShiftConfig{
			TZ:        *mtvTime,
			StartTime: noChange,
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: noChange,
				EndTime:   noChange.Add(5 * fullDay),
			}, {
				StartTime: noChange.Add(7 * fullDay),
				EndTime:   noChange.Add(12 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: noChange,
				EndTime:   noChange.Add(5 * fullDay),
			}, {
				StartTime: noChange.Add(7 * fullDay),
				EndTime:   noChange.Add(12 * fullDay),
			},
		},
	}, {
		name: "Shift spans PST -> PDT",
		cfg: &rotang.ShiftConfig{
			TZ:        *mtvTime,
			StartTime: pstPDT,
		},
		shifts: []rotang.ShiftEntry{
			{
				StartTime: pstPDT,
				EndTime:   pstPDT.Add(5 * fullDay),
			}, {
				StartTime: pstPDT.Add(5 * fullDay),
				EndTime:   pstPDT.Add(10 * fullDay),
			}, {
				StartTime: pstPDT.Add(10 * fullDay),
				EndTime:   pstPDT.Add(15 * fullDay),
			},
		},
		want: []rotang.ShiftEntry{
			{
				StartTime: pstPDT,
				EndTime:   pstPDT.Add(5 * fullDay),
			}, {
				StartTime: pstPDT.Add(5 * fullDay),
				EndTime:   pstPDT.Add(10*fullDay - 1*time.Hour),
			}, {
				StartTime: pstPDT.Add(10*fullDay - 1*time.Hour),
				EndTime:   pstPDT.Add(15*fullDay - 1*time.Hour),
			},
		},
	}}

	tzm := NewTZAdjust()

	for _, tst := range tests {
		shifts, err := tzm.Modify(tst.cfg, tst.shifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Modify(cfg, shifts) = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}
		if diff := pretty.Compare(tst.want, shifts); diff != "" {
			t.Errorf("%s: Modify(cfg, shifts) differ -want +got, %s", tst.name, diff)
		}
	}
}
