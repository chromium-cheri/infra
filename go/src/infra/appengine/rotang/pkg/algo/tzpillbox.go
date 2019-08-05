package algo

import (
	"infra/appengine/rotang"
	"sort"
	"time"
)

// TZPillbox implements a rota Generator scheduling members according to their timezones.
type TZPillbox struct {
}

var _ rotang.RotaGenerator = &TZPillbox{}

// NewTZPillbox returns and instance of the TZPillbox generator.
func NewTZPillbox() *TZPillbox {
	return &TZPillbox{}
}

// Generate generates rotations fairly per time-zone.
func (t *TZPillbox) Generate(sc *rotang.Configuration, start time.Time, previous []rotang.ShiftEntry, members []rotang.Member, shiftsToSchedule int) ([]rotang.ShiftEntry, error) {
	// Turns []rotang.Member into [][]rotang.Member with a slice of members per TZ
	// group.
	// The reason for not using a map here is to have the order of TZs consistent.
	sort.Slice(members, func(i, j int) bool {
		return TimezoneGroup(members[i].TZ) < TimezoneGroup(members[j].TZ)
	})
	var tzMembers [][]rotang.Member
	lastSeen := ""
	for _, m := range members {
		tzGroup := TimezoneGroup(m.TZ)
		if lastSeen != tzGroup {
			tzMembers = append(tzMembers, []rotang.Member{m})
			lastSeen = tzGroup
			continue
		}
		tzMembers[len(tzMembers)-1] = append(tzMembers[len(tzMembers)-1], m)
	}

	// Since a pointer is used for Generate implying Generate won't change it up; better copy it.
	scCopy := *sc
	scCopy.Config.Shifts.ShiftMembers = 1

	pillboxGen := NewPillbox()

	var perTZShifts [][]rotang.ShiftEntry
	for _, ms := range tzMembers {
		shifts, err := pillboxGen.Generate(&scCopy, start, previous, ms, shiftsToSchedule)
		if err != nil {
			return nil, err
		}
		perTZShifts = append(perTZShifts, shifts)
	}
	return tzSlice(perTZShifts)
}

// Name returns the name of the Generator.
func (t *TZPillbox) Name() string {
	return "TZPillbox"
}

// TZConsider indicates if the generator consideres the TimeZones of members.
func (t *TZPillbox) TZConsider() bool {
	return true
}
