package analysis

import (
	"fmt"
	"time"

	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"
)

// This file is the heart of this package.

// comparison is comparison of LUCI and Buildbot tryjobs.
// It is produced by compare and consumed by tmplDetails.
type comparison struct {
	storage.BuilderMigration
	StatusReason   string
	TotalGroups    int
	FalseFailures  []*group
	FalseSuccesses []*group
	AvgTimeDelta   time.Duration // Average overhead of LUCI across patchsets.
}

// compare compares Buildbot and LUCI builds within trustworthy groups.
func compare(groups []*group) *comparison {
	if len(groups) == 0 {
		panic("no groups")
	}
	res := &comparison{
		BuilderMigration: storage.BuilderMigration{AnalysisTime: time.Now().UTC()},
		TotalGroups:      len(groups),
	}

	buildbotBuilds := 0
	avgBuildbotTimeSecs := 0.0
	for _, g := range groups {
		if luciSuccess := g.LUCI.success(); luciSuccess != g.Buildbot.success() {
			if luciSuccess {
				res.FalseSuccesses = append(res.FalseSuccesses, g)
			} else {
				res.FalseFailures = append(res.FalseFailures, g)
			}
		}

		res.AvgTimeDelta += g.LUCI.avgDuration() - g.Buildbot.avgDuration()

		buildbotBuilds += len(g.Buildbot)
		for _, b := range g.Buildbot {
			avgBuildbotTimeSecs += bbutil.Duration(b).Seconds()
		}
	}

	res.Correctness = 1.0 - float64(len(res.FalseSuccesses)+len(res.FalseFailures))/float64(len(groups))

	avgBuildbotTimeSecs /= float64(buildbotBuilds)
	res.AvgTimeDelta /= time.Duration(len(groups))
	buildbotSpeed := 1.0 / avgBuildbotTimeSecs
	luciSpeed := 1.0 / (avgBuildbotTimeSecs + res.AvgTimeDelta.Seconds())
	res.Speed = luciSpeed / buildbotSpeed

	switch {
	case res.Correctness >= 1.0 && res.Speed >= 1.0:
		res.Status = storage.StatusLUCIWAI
		res.StatusReason = "Correct and fast enough"
	case res.Correctness < 1.0 && res.Speed < 1.0:
		res.Status = storage.StatusLUCINotWAI
		res.StatusReason = "Incorrect and too slow"
	case res.Correctness < 1.0:
		res.Status = storage.StatusLUCINotWAI
		res.StatusReason = "Incorrect"
	case res.Speed < 1.0:
		res.Status = storage.StatusLUCINotWAI
		res.StatusReason = "Too slow"
	default:
		panic(fmt.Sprintf("impossible. correctness %f, speed %f", res.Correctness, res.Speed))
	}
	return res
}
