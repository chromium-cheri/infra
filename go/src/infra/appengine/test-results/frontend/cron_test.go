// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"infra/appengine/test-results/model"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/gae/impl/memory"
	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/server/router"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDeleteOldResults(t *testing.T) {
	t.Parallel()

	Convey("deleteOldResultsHandler", t, func() {
		// Prepare context.
		ctx := memory.Use(context.Background())
		ctx, cancelFunc := context.WithTimeout(ctx, 10*time.Minute)
		defer cancelFunc()

		// Put mock data into datastore: 2 old files with DataKeys and OldDataKeys
		// set and 1 recent results that should not be removed.
		year := time.Hour * 24 * 400

		for i := 0; i < 300; i++ {
			So(datastore.Put(ctx, &model.TestFile{
				Name:    "full_results.json",
				LastMod: clock.Get(ctx).Now().Add(-2 * year).UTC(),
				DataKeys: []*datastore.Key{
					datastore.NewKey(ctx, "DataEntry", strconv.Itoa(i)+"a", 0, nil),
					datastore.NewKey(ctx, "DataEntry", strconv.Itoa(i)+"b", 0, nil),
				},
			}), ShouldBeNil)

			So(datastore.Put(ctx, &model.TestFile{
				Name:    "results.json",
				LastMod: clock.Get(ctx).Now().Add(-3 * year).UTC(),
				DataKeys: []*datastore.Key{
					datastore.NewKey(ctx, "DataEntry", strconv.Itoa(i)+"c", 0, nil),
				},
				OldDataKeys: []*datastore.Key{
					datastore.NewKey(ctx, "DataEntry", strconv.Itoa(i)+"d", 0, nil),
					datastore.NewKey(ctx, "DataEntry", strconv.Itoa(i)+"e", 0, nil),
				},
			}), ShouldBeNil)
		}

		So(datastore.Put(ctx, &model.TestFile{
			Name:    "results-small.json",
			LastMod: clock.Get(ctx).Now().Add(-time.Hour * 200 * 24).UTC(),
		}), ShouldBeNil)

		// Disable datastore inconsistency to avoid flaky tests.
		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			datastore.GetTestable(ctx).Consistent(true)
			datastore.GetTestable(ctx).AutoIndex(true)
			datastore.GetTestable(ctx).CatchupIndexes()
			taskqueue.GetTestable(ctx).CreateQueue(deleteKeysQueueName)
			next(c)
		}

		// Set up router and init test server with it.
		r := router.New()
		r.GET(
			"/internal/cron/delete_old_results",
			router.NewMiddlewareChain(withTestingContext),
			deleteOldResultsHandler)
		srv := httptest.NewServer(r)

		// Send request.
		client := &http.Client{}
		resp, err := client.Get(srv.URL + "/internal/cron/delete_old_results")
		So(err, ShouldBeNil)
		defer resp.Body.Close()

		// Verify that old results were deleted.
		datastore.GetTestable(ctx).CatchupIndexes()
		q := datastore.NewQuery("TestFile")
		var remainingFiles []*model.TestFile
		err = datastore.GetAll(ctx, q, &remainingFiles)
		So(err, ShouldBeNil)
		So(len(remainingFiles), ShouldEqual, 1)
		So(remainingFiles[0].Name, ShouldEqual, "results-small.json")

		// Verify that old data is scheduled to be deleted.
		So(
			len(taskqueue.GetTestable(ctx).GetScheduledTasks()[deleteKeysQueueName]),
			ShouldEqual, 600)
	})
}
