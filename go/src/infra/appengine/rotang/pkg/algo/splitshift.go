package algo

import (
	"infra/appengine/rotang"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SplitShift splits shifts into single day shifts.
type SplitShift struct {
}

var _ rotang.ShiftModifier = &SplitShift{}

// NewSplitShift returns a new instance of the SplitShift modifier.
func NewSplitShift() *SplitShift {
	return &SplitShift{}
}

// Name returns the name of the SplitShift modifier.
func (s *SplitShift) Name() string {
	return "SplitShift"
}

// Description returns a short description of the shift modifier.
func (s *SplitShift) Description() string {
	return "Splits shifts up into single day shifts."
}

// Modify splits the shifts into one day shifts.
func (s *SplitShift) Modify(sc *rotang.ShiftConfig, shifts []rotang.ShiftEntry) ([]rotang.ShiftEntry, error) {
	for i := 0; i < len(shifts); i++ {
		start, end := shifts[i].StartTime, shifts[i].EndTime
		for st := start.Add(fullDay); st.Before(end); st = st.Add(fullDay) {
			newShift := shifts[i]
			shifts[i].EndTime = st
			newShift.StartTime = st
			nd := newShift.EndTime.Sub(newShift.StartTime)
			// If a shift starts in PDT and end in PST the shift generator adds an hour to the end time to make the shift
			// line up at 00:00 mtvTime. Conversely going from PST -> PDT an hour is removed.
			if nd < fullDay {
				switch nd {
				case 1 * time.Hour:
					// PDT -> PST
					shifts[i].EndTime = shifts[i].EndTime.Add(1 * time.Hour)
					continue
				case 23 * time.Hour:
					// PST -> PDT
				default:
					return nil, status.Errorf(codes.Internal, "unexpected length of shift: %v", newShift)
				}
			}
			i++
			shifts = append(shifts[:i], append([]rotang.ShiftEntry{newShift}, shifts[i:]...)...)
		}
	}
	return shifts, nil
}
