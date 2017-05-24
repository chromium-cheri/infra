package analysis

import (
	"infra/appengine/luci-migration/bbutil"
	"time"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
)

// group is two sets of builds, for Buildbot and LUCI, that should have same
// results.
// For tryserver, a group is defined by a patchset.
type group struct {
	SetName        string
	LUCI, Buildbot groupSide
}

func (g *group) SetURL() string {
	return bbutil.BuildSetURL(g.SetName)
}

// trustworthy returns true if g can be used for analysis.
func (g *group) trustworthy() bool {
	return g.Buildbot.trustworthy() && g.LUCI.trustworthy()
}

type groupSide []*buildbucket.ApiBuildMessage

func (s groupSide) avgDuration() time.Duration {
	avg := time.Duration(0)
	for _, b := range s {
		avg += bbutil.Duration(b)
	}
	return avg / time.Duration(len(s))
}

// success returns true if at least one build succeeded, otherwise false.
func (s groupSide) success() bool {
	for _, b := range s {
		if b.Result == bbutil.ResultSuccess {
			return true
		}
	}
	return false
}

// trustworthy returns true if s can be used for analysis.
func (s groupSide) trustworthy() bool {
	// If there are no successful builds and less than 3 builds,
	// consider this result too vulnerable to flakes.
	return s.success() || len(s) >= 3
}
