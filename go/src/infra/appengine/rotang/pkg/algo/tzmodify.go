package algo

import (
	"infra/appengine/rotang"
	"time"
)

// TZAdjust handles daylight savings time in generated shifts.
type TZAdjust struct {
}

var _ rotang.ShiftModifier = &TZAdjust{}

// NewTZAdjust returns a new instance of the TZAdjust modifier.
func NewTZAdjust() *TZAdjust {
	return &TZAdjust{}
}

// Name returns the name of the modifier.
func (t *TZAdjust) Name() string {
	return "TZAdjust"
}

// Description returns a short description of the TZAdjust modifier.
func (t *TZAdjust) Description() string {
	return "Handles shifts generated over TimeZone changes."
}

// Modify adjust shifts according to the rotation TimeZone daylight savings time.
func (t *TZAdjust) Modify(sc *rotang.ShiftConfig, shifts []rotang.ShiftEntry) ([]rotang.ShiftEntry, error) {
	_, zoneOffset := sc.StartTime.Zone()
	for i := 0; i < len(shifts); i++ {
		start, end := shifts[i].StartTime.In(&sc.TZ), shifts[i].EndTime.In(&sc.TZ)
		if _, off := start.Zone(); off != zoneOffset {
			diff := time.Duration(zoneOffset-off) * time.Second
			shifts[i].StartTime = shifts[i].StartTime.Add(diff)
			if i > 0 && !shifts[i-1].EndTime.Equal(shifts[i].StartTime) {
				shifts[i-1].EndTime = shifts[i-1].EndTime.Add(diff)
			}
		}
		if _, off := end.Zone(); off != zoneOffset {
			diff := time.Duration(zoneOffset-off) * time.Second
			shifts[i].EndTime = shifts[i].EndTime.Add(diff)
		}
	}
	return shifts, nil
}
