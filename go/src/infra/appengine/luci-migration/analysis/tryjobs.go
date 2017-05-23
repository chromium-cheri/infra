/// Copyright 2016 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package analysis compares buildbucket builds on LUCI and Buildbot.
package analysis

import (
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/retry"

	"bytes"
	"html/template"
	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"

	"github.com/luci/luci-go/common/sync/parallel"
)

// Tryjobs compares LUCI and Buildbot tryjobs.
type Tryjobs struct {
	Buildbucket *buildbucket.Service
	MinBuildSets int // minimum number of patchsets to analyze
}

// comparison is comparison of LUCI and Buildbot tryjobs.
type comparison struct {
	storage.BuilderMigration
	PatchSets       int
	Inconsistencies []inconsistency
	AvgTimeDelta    time.Duration // Average overhead of LUCI across patchsets.
}

// tmplDetails is an HTML template that renders report details.
// It accepts a comparison as an argument.
var tmplDetails = template.Must(template.New("report").Parse(`
<table>
</table>
`))

// inconsistency describes an instance of inconsistency between Buildbot and
// LUCI.
//
// If at least one Buildbot build succeeds in the set, there must be a
// succeeding build on LUCI too.
// If there are no succeeding builds on Buildbot there must be no succeeding
// LUCI builds.
type inconsistency struct {
	// SetName is a name of group of builds.
	//
	// For tryjobs, SetName is the value of "buildset" build tag,
	// which specifies the patchset.
	SetName        string
	BuildbotBuilds []*buildbucket.ApiBuildMessage
	LUCIBuilds     []*buildbucket.ApiBuildMessage
}

// Analyze compares Buildbot and LUCI builds in up to buildSets patches.
// The higher the buildSets is, the more statistically significant the results
// are.
func (t *Tryjobs) Analyze(c context.Context, buildSets int,
	buildbotBuilder, luciBuilder BucketBuilder) (result *storage.BuilderMigration, detailsHTML string, err error) {

	logging.Infof(c, "comparing %q to %q", luciBuilder, buildbotBuilder)

	// Fetch build sets to compare.
	var buildbotBuildSets, luciBuildSets map[string]*buildSet
	err = parallel.FanOutIn(func(work chan<- func() error) {
		work <- func() error {
			var err error
			buildbotBuildSets, err = t.getBuildSets(c, buildbotBuilder, buildSets)
			if err != nil {
				return errors.Annotate(err).Reason("could not fetch Buildbot builds").Err()
			}
			return nil
		}
		work <- func() error {
			var err error
			luciBuildSets, err = t.getBuildSets(c, luciBuilder, buildSets)
			if err != nil {
				return errors.Annotate(err).Reason("could not fetch LUCI builds").Err()
			}
			return nil
		}
	})
	switch {
	case err != nil:
		return nil, "", err

	case len(buildbotBuildSets) == 0:
		// TODO(nodir): distinguish from StatusMigrated
		mig := &storage.BuilderMigration{Status: storage.StatusNotEnoughData}
		return mig, "Buildbot builds not found", nil

	case len(buildbotBuildSets) < t.MinBuildSets:
		mig := &storage.BuilderMigration{Status: storage.StatusNotEnoughData}
		return mig, "Not enough buildbot builds", nil

	case len(luciBuildSets) == 0:
		mig := &storage.BuilderMigration{Status: storage.StatusNotEnoughData}
		return mig, "LUCI builds not found", nil

	case len(luciBuildSets) < t.MinBuildSets:
		mig := &storage.BuilderMigration{Status: storage.StatusNotEnoughData}
		return mig, "Not enough LUCI builds", nil
	}

	// Compare the build sets.
	comparison := compareBuildSets(buildbotBuildSets, luciBuildSets, t.MinBuildSets)

	detailsBuf := &bytes.Buffer{}
	if err := tmplDetails.Execute(detailsBuf, comparison); err != nil {
		return nil, "", errors.Annotate(err).Reason("could not render report template").Err()
	}
	return &comparison.BuilderMigration, detailsBuf.String(), nil
}

func compareBuildSets(buildbotBuildSets, luciBuildSets map[string]*buildSet, minCommon int) *comparison {
	buildbotTimeSecs := 0.0
	buildbotBuilds := 0
	for _, set := range buildbotBuildSets {
		for _, b := range set.builds {
			buildbotTimeSecs += bbutil.BuildTime(b).Seconds()
			buildbotBuilds++
		}
	}
	avgBuildbotTime := time.Duration(int(buildbotTimeSecs)/buildbotBuilds) * time.Second

	res := &comparison{}
	commonSets := 0
	for setName, luciSet := range luciBuildSets {
		buildbotSet := buildbotBuildSets[setName]
		if buildbotSet == nil {
			continue
		}

		res.AvgTimeDelta += luciSet.avgCycleTime() - buildbotSet.avgCycleTime()
		commonSets++

		if buildbotSet.success == luciSet.success {
			res.PatchSets++
		} else {
			res.Inconsistencies = append(res.Inconsistencies, inconsistency{
				SetName:        setName,
				BuildbotBuilds: buildbotSet.builds,
				LUCIBuilds:     luciSet.builds,
			})
		}
	}
	res.AvgTimeDelta /= time.Duration(commonSets)
	res.Speed = float64(avgBuildbotTime+res.AvgTimeDelta) / float64(avgBuildbotTime)
	res.Correctness = 1.0 - float64((len(res.Inconsistencies))/(len(res.Inconsistencies)+res.PatchSets))
	switch {
	case commonSets < minCommon:
		res.Status = storage.StatusNotEnoughData
	case res.Speed < 1 && res.Correctness < 1:
		res.Status = storage.StatusLUCINotWAI
	default:
		res.Status = storage.StatusLUCIWAI
	}
	return res
}

// getBuildSets returns build sets suitable for analysis.
// Builds are grouped by buildset.
// Excludes build sets that don't have successful builds and there is less than
// 3 builds.
func (t *Tryjobs) getBuildSets(c context.Context, builder BucketBuilder, limit int) (map[string]*buildSet, error) {
	// Fetch builds concurrently into a channel.
	fetchCtx, cancelFetch := context.WithCancel(c)
	builds := make(chan *buildbucket.ApiBuildMessage)
	var fetchErr error
	go func() {
		defer close(builds)
		fetchErr = t.fetchCompletedBuilds(fetchCtx, builder, builds)
	}()

	// Group builds while fetching.
	sets := map[string]*buildSet{}
	for b := range builds {
		setName := ""
		for _, t := range b.Tags {
			if k, v := bbutil.ParseTag(t); k == "buildset" {
				setName = v
				break
			}
		}
		if setName == "" {
			logging.Infof(c, "skipped build %d: no buildset tag\n", b.Id)
			continue
		}

		set := sets[setName]
		if set == nil {
			set = &buildSet{}
			sets[setName] = set
			if len(sets) >= limit {
				// Stop fetching when going beyond the limit, not when
				// reaching the limit to avoid returning a build set consisting
				// of only one build. Such a build set is likely to be
				// discarded.
				cancelFetch()
				// Let the execution continue. The builds channel will close.
			}
		}

		set.builds = append(set.builds, b)
		set.success = set.success || b.Result == bbutil.ResultSuccess
	}

	// The fetching goroutine must exit by this time.
	if fetchErr != nil && fetchErr != context.Canceled {
		return nil, fetchErr
	}

	// Exclude build sets not suitable for analysis.
	for name, set := range sets {
		if !set.success && len(set.builds) < 3 {
			// mutating map while iterating is safe in Go
			delete(sets, name)
		}
	}
	return sets, nil
}

// fetchCompletedBuilds fetches completet builds of a builder since a certain
// point in time.
func (t *Tryjobs) fetchCompletedBuilds(c context.Context, builder BucketBuilder, builds chan<- *buildbucket.ApiBuildMessage) error {
	req := t.Buildbucket.Search()
	req.Context(c)
	req.Bucket(builder.Bucket)
	req.Tag("builder:" + builder.Builder)
	req.Status(bbutil.StatusCompleted)
	req.MaxBuilds(100)

	for {
		var batch *buildbucket.ApiSearchResponseMessage
		err := retry.Retry(c, retry.Default,
			func() error {
				res, err := req.Do()
				if err != nil {
					return err
				}
				if res.Error != nil {
					return errors.New(res.Error.Message)
				}
				batch = res
				return nil
			},
			func(err error, wait time.Duration) {
				logging.WithError(err).Warningf(c, "transient RPC error while searching builds; will retry in %s", wait)
			})
		if err != nil {
			return err
		}

		for _, b := range batch.Builds {
			if err := c.Err(); err != nil {
				return err
			}

			builds <- b
		}

		if len(batch.Builds) == 0 || batch.NextCursor == "" {
			break
		}
		req.StartCursor(batch.NextCursor)
	}

	return nil
}

type buildSet struct {
	builds  []*buildbucket.ApiBuildMessage
	success bool // true if any of the builds is successful
}

func (s *buildSet) avgCycleTime() time.Duration {
	avg := time.Duration(0)
	for _, b := range s.builds {
		avg += bbutil.BuildTime(b)
	}
	return avg / time.Duration(len(s.builds))
}

// BucketBuilder is a combination of a build bucket and a builder name.
type BucketBuilder struct {
	Bucket  string
	Builder string
}

// String implements fmt.Stringer.
func (b BucketBuilder) String() string {
	return b.Bucket + ":" + b.Builder
}
