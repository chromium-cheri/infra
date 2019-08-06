package algo

import (
	"infra/appengine/rotang"
	"sort"
	"time"
)

// TZRandom implements a rota Generator scheduling members according to their timezones.
type TZRandom struct {
}

var _ rotang.RotaGenerator = &TZRandom{}

// NewTZRandom returns and instance of the TZRandom generator.
func NewTZRandom() *TZRandom {
	return &TZRandom{}
}

// Generate generates rotations fairly per time-zone.
func (t *TZRandom) Generate(sc *rotang.Configuration, start time.Time, previous []rotang.ShiftEntry, members []rotang.Member, shiftsToSchedule int) ([]rotang.ShiftEntry, error) {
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

	randomGen := NewRandomGen()

	var perTZShifts [][]rotang.ShiftEntry
	for _, ms := range tzMembers {
		shifts, err := randomGen.Generate(&scCopy, start, previous, ms, shiftsToSchedule)
		if err != nil {
			return nil, err
		}
		perTZShifts = append(perTZShifts, shifts)
	}
	return tzSlice(perTZShifts)
}

// Name returns the name of the Generator.
func (t *TZRandom) Name() string {
	return "TZRandom"
}

// TZConsider indicates if the generator considers the TimeZones of members.
func (t *TZRandom) TZConsider() bool {
	return true
}
