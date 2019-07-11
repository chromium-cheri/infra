package algo

import (
	"context"
	"infra/appengine/rotang"
	"sort"
	"time"

	"go.chromium.org/luci/common/logging"
)

// TZRecent implements a rota Generator scheduling members according to their timezones.
type TZRecent struct {
}

var _ rotang.RotaGenerator = &TZRecent{}

// NewTZRecent returns and instance of the TZRecent generator.
func NewTZRecent() *TZRecent {
	return &TZRecent{}
}

// Generate generates rotations fairly per time-zone.
func (t *TZRecent) Generate(ctx context.Context, sc *rotang.Configuration, start time.Time, previous []rotang.ShiftEntry, members []rotang.Member, shiftsToSchedule int) ([]rotang.ShiftEntry, error) {
	// Turns []rotang.Member into [][]rotang.Member with a slice of members per TZ.
	// The reason for not using a map here is to have the order of TZs consistent.
	sort.Slice(members, func(i, j int) bool {
		return members[i].TZ.String() < members[j].TZ.String()
	})
	var tzMembers [][]rotang.Member
	lastSeen := ""
	for _, m := range members {
		if lastSeen != m.TZ.String() {
			tzMembers = append(tzMembers, []rotang.Member{m})
			lastSeen = m.TZ.String()
			continue
		}
		tzMembers[len(tzMembers)-1] = append(tzMembers[len(tzMembers)-1], m)
	}

	// Since a pointer is used for Generate implying Generate won't change it up; better copy it.
	scCopy := *sc
	scCopy.Config.Shifts.ShiftMembers = 1

	recentGen := NewRecent()

	var perTZShifts [][]rotang.ShiftEntry
	for idx, ms := range tzMembers {
		logging.Infof(ctx, "idx: %d members: %v", idx, ms)
		shifts, err := recentGen.Generate(ctx, &scCopy, start, previous, ms, shiftsToSchedule)
		if err != nil {
			return nil, err
		}
		logging.Infof(ctx, "idx: %d adding: %v in to perTZShifts", idx, shifts)
		perTZShifts = append(perTZShifts, shifts)
	}
	for idx, shifts := range perTZShifts {
		logging.Infof(ctx, "idx: %d shifts: %v", idx, shifts)
	}
	return tzSlice(perTZShifts)
}

// Name returns the name of the Generator.
func (t *TZRecent) Name() string {
	return "TZRecent"
}

// TZConsider indicates if the generator consideres the TimeZones of members.
func (t *TZRecent) TZConsider() bool {
	return false
}
