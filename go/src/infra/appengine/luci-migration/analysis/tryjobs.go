/// Copyright 2016 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package analysis compares buildbucket builds on LUCI and Buildbot.
package analysis

import (
	"bytes"
	"sync"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/sync/parallel"

	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"
	"time"
)

const defaultMaxGroups = 200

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
	MinGroups   int // minimum number of patchsets to analyze

	// The higher the buildSets is, the more statistically significant the results
	// are.
	MaxGroups   int
	MaxBuildAge time.Duration
}

func (t *Tryjobs) Analyze(c context.Context, groups int,
	buildbotBuilder, luciBuilder BucketBuilder) (result *storage.BuilderMigration, detailsHTML string, err error) {

	comparison, err := t.analyze(c, buildbotBuilder, luciBuilder)
	if err != nil {
		return nil, "", err
	}

	detailsBuf := &bytes.Buffer{}
	if err := tmplDetails.Execute(detailsBuf, comparison); err != nil {
		return nil, "", errors.Annotate(err).Reason("could not render report template").Err()
	}
	return &comparison.BuilderMigration, detailsBuf.String(), nil
}

func (t *Tryjobs) analyze(c context.Context, buildbotBuilder, luciBuilder BucketBuilder) (*comparison, error) {

	logging.Infof(c, "comparing %q to %q", luciBuilder, buildbotBuilder)

	maxGroups := t.MaxGroups
	if maxGroups <= 0 {
		maxGroups = defaultMaxGroups
	}
	fetchStarted := clock.Now(c)
	groups, err := t.fetch(c, buildbotBuilder, luciBuilder, maxGroups)
	if err != nil {
		return nil, err
	}
	logging.Infof(c, "fetched %d groups in %s", len(groups), clock.Since(c, fetchStarted))

	if len(groups) == 0 || len(groups) < t.MinGroups {
		return &comparison{
			BuilderMigration: storage.BuilderMigration{
				Status:       storage.StatusInsufficientData,
				AnalysisTime: clock.Now(c),
			},
			StatusReason: "Insufficient LUCI and Buildbot builds that share same patchsets",
		}, nil
	}

	// Compare the build sets.
	comparison := compare(groups)
	comparison.AnalysisTime = clock.Now(c)

	detailsBuf := &bytes.Buffer{}
	if err := tmplDetails.Execute(detailsBuf, comparison); err != nil {
		return nil, errors.Annotate(err).Reason("could not render report template").Err()
	}
	return comparison, nil
}

func (t *Tryjobs) fetch(c context.Context, buildbot, luci BucketBuilder, maxGroups int) ([]*group, error) {
	var minCreationDate time.Time
	if t.MaxBuildAge > 0 {
		minCreationDate = clock.Now(c).Add(-t.MaxBuildAge)
	}
	var luciFetchErr error
	const luciBatchSize = 100
	luciBuilds := make(chan *buildbucket.ApiBuildMessage, luciBatchSize)
	luciFetchCtx, cancelLUCIFetcher := context.WithCancel(c)
	go func() {
		defer close(luciBuilds)

		req := t.Buildbucket.Search()
		req.Bucket(luci.Bucket)
		req.Tag(bbutil.FormatTag("builder", luci.Builder))
		req.Status(bbutil.StatusCompleted)
		req.MaxBuilds(luciBatchSize)
		luciFetchErr = bbutil.Search(luciFetchCtx, req, minCreationDate, luciBuilds)
		if luciFetchErr == context.Canceled {
			luciFetchErr = nil
		}
	}()

	type Item struct {
		sync.Mutex
		group
		accepted bool
	}
	items := map[string]*Item{}
	var groups []*group
	var groupsLock sync.Mutex

	considerItem := func(i *Item) {
		i.Lock()
		if i.accepted {
			i.Unlock()
			return
		}
		trustworthy := i.trustworthy()
		if trustworthy {
			i.accepted = true
		}
		i.Unlock()

		if trustworthy {
			groupsLock.Lock()
			if len(groups) == maxGroups {
				groupsLock.Unlock()
				cancelLUCIFetcher()
			} else {
				groups = append(groups, &i.group)
				groupsLock.Unlock()
			}
		}
	}

	err := parallel.WorkPool(10, func(work chan<- func() error) {
		for b := range luciBuilds {
			setName := bbutil.BuildSet(b)
			if setName == "" {
				logging.Debugf(c, "skipped build %d: no buildset tag\n", b.Id)
				continue
			}

			item := items[setName]
			if item == nil {
				item = &Item{}
				item.SetName = setName
				// allocating a slice of 3 builds because we retry at most 2 times
				item.LUCI = make([]*buildbucket.ApiBuildMessage, 0, 3)
				items[setName] = item

				// start fetching Buildbot builds for the same patchset

				work <- func() error {
					req := t.Buildbucket.Search()
					req.Bucket(buildbot.Bucket)
					req.Tag(bbutil.FormatTag("builder", buildbot.Builder))
					req.Status(bbutil.StatusCompleted)
					req.Tag(bbutil.FormatTag(bbutil.BuildSetTag, setName))
					builds, err := bbutil.SearchAll(c, req, minCreationDate)
					if err != nil {
						// cancel LUCI build fetcher, which will close
						// luciBuilds channel, which will stop the work
						// generator.
						cancelLUCIFetcher()
						return err
					}

					item.Lock()
					item.Buildbot = builds
					item.Unlock()

					considerItem(item)
					return nil
				}
			}

			item.Lock()
			item.LUCI = append(item.LUCI, b)
			item.Unlock()
			considerItem(item)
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
	default:
		return groups, nil
	}
}

//
//// fetchBuilds sends build sets suitable for analysis to dest
//// until c is closed.
//func (t *Tryjobs) fetchBuildSets(c context.Context, builder BucketBuilder, dest chan<- fetchedBuildSet) error {
//	// Fetch builds concurrently into a channel.
//	const batchSize = 100
//	builds := make(chan *buildbucket.ApiBuildMessage, batchSize)
//	var fetchErr error
//	go func() {
//		defer close(builds)
//
//		req := t.Buildbucket.Search()
//		req.Bucket(builder.Bucket)
//		req.Tag(bbutil.FormatTag("builder", builder.Builder))
//		req.Status(bbutil.StatusCompleted)
//		req.MaxBuilds(batchSize)
//		fetchErr = bbutil.Search(c, req, builds)
//	}()
//
//	type Item struct {
//		buildSet
//		sent bool
//	}
//	items := map[string]*Item{}
//
//	// Group builds while fetching.
//	for b := range builds {
//		setName := bbutil.BuildSet(b)
//		if setName == "" {
//			logging.Debugf(c, "skipped build %d: no buildset tag\n", b.Id)
//			continue
//		}
//
//		///results.BuildCount++
//		//
//		//// builds are being fetched in newest-to-oldest order.
//		//creationTime := bbutil.ParseTimestamp(b.CreatedTs)
//		//if results.NewestBuildCreationTime.IsZero() {
//		//	results.NewestBuildCreationTime = creationTime
//		//}
//		//results.OldestBuildCreationTime = creationTime
//
//		item := items[setName]
//		if item == nil {
//			item = &Item{}
//			// allocating a slice of 3 builds because CQ retries at most 2 times
//			item.buildSet = make(buildSet, 0, 3)
//			items[setName] = item
//			//if len(buildSets) >= limit {
//			//	// Stop fetching when going beyond the limit, not when
//			//	// reaching the limit to avoid returning a build set consisting
//			//	// of only one build. Such a build set is likely to be
//			//	// discarded.
//			//	cancelFetch()
//			//	// Let the execution continue. The builds channel will be closed
//			//	// by the fetching goroutine.
//			//}
//		}
//
//		item.buildSet = append(item.buildSet, b)
//		if !item.sent && item.suitableForAnalysis() {
//			select {
//			case dest <- fetchedBuildSet{buildSet: &item.buildSet, name: setName}:
//				item.sent = true
//			case <-c.Done():
//				return c.Err()
//			}
//		}
//	}
//	return fetchErr
//	//
//	//// The fetching goroutine must exit by this time.
//	//if fetchErr != nil {
//	//	return nil, fetchErr
//	//}
//	//
//	//// Exclude build sets not suitable for analysis.
//	//for name, set := range buildSets {
//	//	if !set.success && len(set.builds) < 3 {
//	//		delete(buildSets, name)
//	//	}
//	//}
//	//return results, nil
//}
