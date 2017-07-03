// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"

	"infra/appengine/test-results/model"
)

type testLocTaskQueueParams struct {
	Master              string       `json:"master"`
	Builder             string       `json:"builder"`
	BuildNumber         model.Number `json:"build_number"`
	TestType            string       `json:"test_type"`
	StepName            string       `json:"step_name"`
	CompressedLocations []byte       `json:"compressed_locations"`
}

func compressTestLocs(locs *map[string]model.TestLocation) ([]byte, error) {
	serializedLocs, err := json.Marshal(locs)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(serializedLocs); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func decompressTestLocs(compressed []byte) (*map[string]model.TestLocation, error) {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, errors.New("failed to read compressed data")
	}

	serializedLocs, err := ioutil.ReadAll(r)
	if err != nil {
		return nil, errors.New("failed to decompress data")
	}

	var locs *map[string]model.TestLocation
	if err := json.Unmarshal(serializedLocs, locs); err != nil {
		return nil, errors.New("failed to parse test locations")
	}

	return locs, nil
}

func httpErr(ctx *router.Context, msg string, code int, err error) {
	logging.WithError(err).Errorf(ctx.Context, msg)
	http.Error(ctx.Writer, msg, http.StatusBadRequest)
}

func testLocationFilterHandler(ctx *router.Context) {
	c := ctx.Context
	paramBytes, err := ioutil.ReadAll(ctx.Request.Body)
	if err != nil {
		httpErr(ctx, "Failed to read request body", http.StatusBadRequest, err)
		return
	}

	var params testLocTaskQueueParams
	if err = json.Unmarshal(paramBytes, params); err != nil {
		httpErr(ctx, "Failed to parse request body", http.StatusBadRequest, err)
		return
	}

	locs, err := decompressTestLocs(params.CompressedLocations)
	if err != nil {
		httpErr(ctx, "Failed to decompress test locations", http.StatusBadRequest, err)
		return
	}

	filteredLocs := filterTestLocations(c, locs)
	params.CompressedLocations, err = compressTestLocs(filteredLocs)
	if err != nil {
		httpErr(ctx, "Failed to compress filtered locations", http.StatusInternalServerError, err)
		return
	}

	payload, err := json.Marshal(params)
	if err != nil {
		httpErr(ctx, "Failed to create task params for uploading locations.", http.StatusInternalServerError, err)
		return
	}

	logging.Debugf(c, "Create a task with %d byte payload to upload %d test locations", len(payload), len(*filteredLocs))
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
		// We treat ErrNoSuchEntity or any other error in the same way: we report
		// the location. This may cause a few more additional locations to be
		// reported, but this should not be an issue.
		if merr[idx] != nil || newTestLoc.File != oldTestLoc.File || newTestLoc.Line != oldTestLoc.Line {
			filteredTestLocations[testName] = newTestLoc
		}
	}

	return &filteredTestLocations
}
