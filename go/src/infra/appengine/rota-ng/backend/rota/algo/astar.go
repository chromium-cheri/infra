package algo

import (
	"infra/appengine/rota-ng/backend/rota"
	"sort"
	"time"
)

type byEmail []rota.Member

func (b byEmail) Less(i, j int) bool {
	return b[i].Email < b[j].Email
}

func (b byEmail) Len() int {
	return len(b)
}

func (b byEmail) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

func LeSort(sc *rota.ShiftConfig, start time.Time, previous []rota.ShiftEntry, members []rota.Member, shiftsToSchedule int) ([]rota.ShiftEntry, error) {
	var usMembers, otherMembers []rota.Member
	for _, m := range members {
		if m.TZ.String() != "US/Pacific" {
			otherMembers = append(otherMembers, m)
			continue
		}
		usMembers = append(usMembers, m)
	}

	sort.Sort(byEmail(usMembers))
	sort.Sort(byEmail(otherMembers))
	memberPool := append(usMembers, otherMembers...)

	var res []rota.ShiftEntry

	for i, j := 0, 0; i < shiftsToSchedule; i++ {
		for shiftIdx := range sc.Shifts {
			shiftStart, shiftEnd := shiftStartEnd(start, i, shiftIdx, sc)
			se := rota.ShiftEntry{
				Idx:       shiftIdx,
				StartTime: shiftStart,
				EndTime:   shiftEnd,
			}
			for ocIdx := 0; ocIdx < sc.ShiftMembers; j++ {
				propMember := memberPool[j%(len(memberPool))]
				if personalOutage(shiftStart, sc.Length, sc.Shifts[shiftIdx].Duration, propMember) {
					continue
				}
				se.OnCall = append(se.OnCall, propMember)
				ocIdx++
			}
			res = append(res, se)
		}
	}
	return res, nil
}

func shiftStartEnd(start time.Time, shiftNumber, shiftIdx int, sc *rota.ShiftConfig) (time.Time, time.Time) {
	hour, minute := sc.StartTime.UTC().Hour(), sc.StartTime.Minute()
	year, month, day := start.UTC().Date()
	shiftStart := time.Date(year, month, day, hour, minute, 0, 0, time.UTC).Add(time.Duration(shiftNumber) *
		time.Duration(sc.Length+sc.Skip) * time.Hour * 24)
	if shiftIdx > 0 && shiftIdx < len(sc.Shifts) {
		shiftStart = shiftStart.Add(sc.Shifts[shiftIdx].Duration)
	}
	shiftEnd := shiftStart.Add(time.Duration(sc.Length) * time.Hour * 24)
	return shiftStart.In(start.Location()), shiftEnd.In(start.Location())
}

func personalOutage(shiftStart time.Time, shiftDays int, shiftDuration time.Duration, member rota.Member) bool {
	for _, outage := range member.OOO {
		for i := 0; i < shiftDays; i++ {
			todayStart := shiftStart.Add(time.Duration(i) * time.Hour * 24)
			todayEnd := todayStart.Add(shiftDuration)
			outageEnd := outage.Start.Add(outage.Duration)
			if outage.Start.After(todayStart) && outage.Start.Before(todayEnd) ||
				outageEnd.Before(todayEnd) && outageEnd.After(todayStart) {
				return true
			}
		}
	}
	return false
}
