// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/server/router"

	"infra/appengine/test-results/model"
)

func testLocationFilterHandler(ctx *router.Context) {
}

func filterTestLocations(c context.Context, testLocs *map[string]model.TestLocation) *map[string]model.TestLocation {
	if testLocs == nil {
		return nil
	}

	// Filter test locations to only include changed locations. This does not use
	// transactions so it's possible that we'll report same test location several
	// times, but that's okay as long as we won't be reporting it each time a test
	// is run.
	oldTestLocs := make([]*model.TestLocation, 0, len(*testLocs))
	for testName := range *testLocs {
		oldTestLocs = append(oldTestLocs, &model.TestLocation{ID: testName})
	}

	err := datastore.Get(c, oldTestLocs)
	merr, ok := err.(errors.MultiError)
	if !ok {
		return nil
	}

	filteredTestLocations := make(map[string]model.TestLocation)
	for idx, oldTestLoc := range oldTestLocs {
		testName := oldTestLoc.ID
		newTestLoc := (*testLocs)[testName]
		if merr[idx] != nil || newTestLoc.File != oldTestLoc.File || newTestLoc.Line != oldTestLoc.Line {
			filteredTestLocations[testName] = newTestLoc
		}
	}

	return &filteredTestLocations
}
