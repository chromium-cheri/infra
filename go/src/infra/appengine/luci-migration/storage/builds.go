package storage

import (
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/buildbucket"
)

type (
	// BuildSet entity contains success/failure info about a (builder, build set)
	// It is stored as a part of BuilderBuilds.
	BuildSet struct {
		Parent         *datastore.Key `gae:"$parent"` // Builder entity
		ID             string         `gae:"$id"`     // the build set string
		LUCI, Buildbot BuildSetSide
	}

	// Build is one buildbucket build.
	Build struct {
		ID           int64
		Status       buildbucket.Status
		CreationDate time.Time
		URL          string
		RunDuration  time.Duration
	}

	BuildSetSide struct {
		Builds []Build
	}
)

// CorrectnessTrustworthy returns true if s can be used for correctness
// comparison.
func (s *BuildSetSide) CorrectnessTrustworthy() bool {
	failures := 0
	for _, b := range s.Builds {
		switch b.Status {
		case buildbucket.StatusSuccess:
			return true
		case buildbucket.StatusFailure:
			failures++
			if failures >= 3 {
				return true
			}

		}
	}
	return false
}

// CorrectnessTrustworthy returns true if s can be used for correctness
// comparison.
func (s *BuildSet) CorrectnessTrustworthy() bool {
	return s.Buildbot.CorrectnessTrustworthy() && s.LUCI.CorrectnessTrustworthy()
}
