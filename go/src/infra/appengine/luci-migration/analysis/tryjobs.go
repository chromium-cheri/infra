/// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package analysis compares buildbucket builds on LUCI and Buildbot.
package analysis

import (
	"bytes"
	"fmt"
	"sync"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/sync/parallel"

	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"
)

// DefaultMaxGroups is the default number of build groups to fetch.
const DefaultMaxGroups = 200

// BucketBuilder is a combination of a build bucket and a builder name.
type BucketBuilder struct {
	Bucket  string
	Builder string
}

// String implements fmt.Stringer.
func (b BucketBuilder) String() string {
	return b.Bucket + ":" + b.Builder
}

// Tryjobs compares LUCI and Buildbot tryjobs.
type Tryjobs struct {
	Buildbucket *buildbucket.Service
	MinGroups   int // minimum number of build groups to analyze

	// MaxGroups is the number of groups to fetch.
	// The higher it is, the more statistically significant the results
	// are. If <0, defaults to DefaultMaxGroups.
	MaxGroups int
	// MaxBuildAge, if >0, is the maximum age of builds to consider.
	MaxBuildAge time.Duration
}

// Analyze compares buildbot and LUCI tryjobs.
func (t *Tryjobs) Analyze(c context.Context, buildbotBuilder, luciBuilder BucketBuilder) (
	result *storage.BuilderMigration, detailsHTML string, err error) {

	comp, err := t.analyze(c, buildbotBuilder, luciBuilder)
	if err != nil {
		return nil, "", err
	}

	detailsBuf := &bytes.Buffer{}
	if err := tmplDetails.Execute(detailsBuf, comp); err != nil {
		return nil, "", errors.Annotate(err).Reason("could not render report template").Err()
	}
	return &comp.BuilderMigration, detailsBuf.String(), nil
}

func (t *Tryjobs) analyze(c context.Context, buildbotBuilder, luciBuilder BucketBuilder) (*comparison, error) {
	logging.Infof(c, "comparing %q to %q", luciBuilder, buildbotBuilder)

	var minCreationDate time.Time
	if t.MaxBuildAge > 0 {
		minCreationDate = clock.Now(c).Add(-t.MaxBuildAge)
	}

	groups, err := t.fetch(c, buildbotBuilder, luciBuilder, minCreationDate)
	if err != nil {
		return nil, err
	}

	var comp *comparison
	if len(groups) == 0 || len(groups) < t.MinGroups {
		reason := "Insufficient LUCI and Buildbot builds that share same patchsets"
		if t.MaxBuildAge > 0 {
			reason += fmt.Sprintf(" in last %s", t.MaxBuildAge)
		}
		comp = &comparison{
			BuilderMigration: storage.BuilderMigration{Status: storage.StatusInsufficientData},
			StatusReason:     reason,
		}
	} else {
		// Compare the build sets.
		comp = compare(groups)
	}
	comp.AnalysisTime = clock.Now(c)
	comp.MinBuildCreationDate = minCreationDate
	return comp, nil
}

// fetch fetches Buildbot and LUCI builds, groups and joins them by patchset
// until it collects maxGroups trustworthy groups.
// The builds in groups are ordered from oldest to newest.
func (t *Tryjobs) fetch(c context.Context, buildbot, luci BucketBuilder, minCreationDate time.Time) ([]*group, error) {
	maxGroups := t.MaxGroups
	if maxGroups <= 0 {
		maxGroups = DefaultMaxGroups
	}

	// LUCI builds are scheduled for a fraction of patchsets, so we should avoid
	// fetching Buildbot builds that will be later discarded because there are
	// no corresponding LUCI builds.
	//
	// The algorithm:
	// - start fetching LUCI builds
	// - for each new buildset, make a group and fetch corresponding Buildbot
	//   builds
	// - If the group is not trustworthy, discard
	// - stop fetching LUCI builds when maxGroups groups are collected

	var luciFetchErr error
	const luciBatchSize = 100
	// luciBuilds channel controls the lifetime of this function.
	luciBuilds := make(chan *buildbucket.ApiBuildMessage, luciBatchSize)
	luciFetchCtx, cancelLUCIFetcher := context.WithCancel(c)
	// Start fetching completed LUCI builds for the builder
	// until luciFetchCtx is cancelled.
	// Then close the luciBuilds channel.
	go func() {
		defer close(luciBuilds)

		req := t.Buildbucket.Search()
		req.Bucket(luci.Bucket)
		req.Status(bbutil.StatusCompleted)
		req.Tag(bbutil.FormatTag("builder", luci.Builder))
		req.MaxBuilds(luciBatchSize)
		luciFetchErr = bbutil.Search(luciFetchCtx, req, minCreationDate, luciBuilds)
		if luciFetchErr == context.Canceled {
			luciFetchErr = nil
		}
	}()

	var result []*group // return value
	var resultLock sync.Mutex
	// Item is an intermediate representation of a group.
	type Item struct {
		sync.Mutex
		group
		accepted bool // true if the item was added to result
	}
	items := map[string]*Item{}

	locked := func(i *Item, fn func()) {
		i.Lock()
		defer i.Unlock()
		fn()
	}

	// consider evaluates if the item can be added to the result.
	// It must be called with i.Mutex acquired.
	consider := func(i *Item) {
		if i.accepted {
			return
		}
		trustworthy := i.trustworthy()
		if trustworthy {
			i.accepted = true
		}

		if trustworthy {
			resultLock.Lock()
			if len(result) == maxGroups {
				resultLock.Unlock()
				cancelLUCIFetcher()
			} else {
				result = append(result, &i.group)
				resultLock.Unlock()
			}
		}
	}

	err := parallel.WorkPool(10, func(work chan<- func() error) {
		// this loop stops when cancelLUCIFetcher() is called
		for b := range luciBuilds {
			buildSet := bbutil.BuildSet(b)
			if buildSet == "" {
				logging.Debugf(c, "skipped build %d: no buildset tag\n", b.Id)
				continue
			}

			item := items[buildSet]
			if item == nil {
				item = &Item{}
				item.SetName = buildSet
				item.SetURL = bbutil.BuildSetURL(buildSet)
				// allocating a slice of 3 builds because we retry at most 2 times
				item.LUCI = make(groupSide, 0, 3)
				items[buildSet] = item

				// start fetching Buildbot builds for the same buildset.
				work <- func() error {
					if c.Err() != nil {
						return c.Err() // exit early
					}

					req := t.Buildbucket.Search()
					req.Bucket(buildbot.Bucket)
					req.Status(bbutil.StatusCompleted)
					req.Tag(
						bbutil.FormatTag("builder", buildbot.Builder),
						bbutil.FormatTag(bbutil.TagBuildSet, buildSet))
					builds, err := bbutil.SearchAll(c, req, minCreationDate)
					if err != nil {
						// cancel LUCI build fetcher, which will close
						// luciBuilds channel, which will stop the work
						// generator.
						cancelLUCIFetcher()
						return err
					}

					locked(item, func() {
						item.Buildbot = builds
						item.Buildbot.reverse()
						consider(item)
					})
					return nil
				}
			}

			locked(item, func() {
				// temporarily add in the reverse order
				item.LUCI = append(item.LUCI, b)
				consider(item)
			})
		}
	})

	// All goroutines defined above must exit by this time.

	switch {
	case err != nil:
		return nil, err
	case luciFetchErr != nil:
		return nil, luciFetchErr
	case c.Err() != nil:
		return nil, c.Err()
	}

	for _, g := range result {
		g.LUCI.reverse()
	}
	return result, nil
}
