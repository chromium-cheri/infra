// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"infra/appengine/test-results/model"
	"net/http"
	"net/http/httptest"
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

		createEntities := func(
			name string, lastMod time.Time, data []string, oldData []string) {
			var dataKeys []*datastore.Key
			var oldDataKeys []*datastore.Key
			for _, datum := range data {
				de := model.DataEntry{Data: []byte(datum)}
				So(datastore.Put(ctx, &de), ShouldBeNil)
				dataKeys = append(dataKeys, datastore.KeyForObj(ctx, &de))
			}
			for _, datum := range oldData {
				de := model.DataEntry{Data: []byte(datum)}
				So(datastore.Put(ctx, &de), ShouldBeNil)
				oldDataKeys = append(oldDataKeys, datastore.KeyForObj(ctx, &de))
			}
			So(datastore.Put(ctx, &model.TestFile{
				Name:        name,
				LastMod:     lastMod,
				DataKeys:    dataKeys,
				OldDataKeys: oldDataKeys,
			}), ShouldBeNil)
		}

		// Put mock data into datastore: 600 old files with DataKeys and OldDataKeys
		// set and 1 recent file that should not be removed.
		year := time.Hour * 24 * 400
		for i := 0; i < 300; i++ {
			createEntities(
				"full_results.json", clock.Get(ctx).Now().Add(-2*year).UTC(),
				[]string{"a", "b"}, []string{},
			)

			createEntities(
				"results.json", clock.Get(ctx).Now().Add(-2*year).UTC(),
				[]string{"c"}, []string{"d", "e"},
			)
		}

		createEntities("results-small.json",
			clock.Get(ctx).Now().Add(-time.Hour*200*24).UTC(),
			[]string{"foo"}, []string{},
		)

		// Disable datastore inconsistency to avoid tests flakiness.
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

		// Verify that old files were deleted.
		datastore.GetTestable(ctx).CatchupIndexes()
		q := datastore.NewQuery("TestFile")
		var remainingFiles []*model.TestFile
		So(datastore.GetAll(ctx, q, &remainingFiles), ShouldBeNil)
		So(len(remainingFiles), ShouldEqual, 1)
		So(remainingFiles[0].Name, ShouldEqual, "results-small.json")

		// Verify that old data entities were deleted.
		q = datastore.NewQuery("DataEntry")
		var remainingDataEntries []*model.DataEntry
		So(datastore.GetAll(ctx, q, &remainingDataEntries), ShouldBeNil)
		So(len(remainingDataEntries), ShouldEqual, 1)
		So(string(remainingDataEntries[0].Data), ShouldEqual, "foo")
	})
}
