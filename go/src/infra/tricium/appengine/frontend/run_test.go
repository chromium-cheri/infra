// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/track"
	"infra/tricium/appengine/common/triciumtest"
)

func TestRunJSONHandler(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			next(c)
		}

		r := router.New()
		mw := router.NewMiddlewareChain(withTestingContext)
		r.GET("/run-json/:runId", mw, runJSONHandler)
		srv := httptest.NewServer(r)
		client := &http.Client{}

		// Add completed request.
		var runID int64 = 4321
		request := &track.AnalyzeRequest{
			ID: runID,
		}
		So(ds.Put(ctx, request), ShouldBeNil)
		requestKey := ds.KeyForObj(ctx, request)
		So(ds.Put(ctx, &track.AnalyzeRequestResult{
			ID:     1,
			Parent: requestKey,
			State:  tricium.State_SUCCESS,
		}), ShouldBeNil)
		run := &track.WorkflowRun{
			ID:        1,
			Parent:    requestKey,
			Functions: []string{"Hello"},
		}
		So(ds.Put(ctx, run), ShouldBeNil)
		runKey := ds.KeyForObj(ctx, run)
		So(ds.Put(ctx, &track.WorkflowRunResult{
			ID:     1,
			Parent: runKey,
			State:  tricium.State_SUCCESS,
		}), ShouldBeNil)
		platform := tricium.Platform_UBUNTU
		functionKey := ds.NewKey(ctx, "FunctionRun", "Hello", 0, runKey)
		So(ds.Put(ctx, &track.FunctionRun{
			ID:      "Hello",
			Parent:  runKey,
			Workers: []string{"Hello_UBUNTU"},
		}), ShouldBeNil)
		So(ds.Put(ctx, &track.FunctionRunResult{
			ID:     1,
			Parent: functionKey,
			State:  tricium.State_SUCCESS,
		}), ShouldBeNil)
		worker := &track.WorkerRun{
			ID:       "Hello_UBUNTU",
			Parent:   functionKey,
			Platform: platform,
		}
		So(ds.Put(ctx, worker), ShouldBeNil)
		workerKey := ds.KeyForObj(ctx, worker)
		So(ds.Put(ctx, &track.WorkerRunResult{
			ID:          1,
			Parent:      workerKey,
			Function:    "Hello",
			Platform:    tricium.Platform_UBUNTU,
			State:       tricium.State_SUCCESS,
			NumComments: 1,
		}), ShouldBeNil)

		Convey("Successful request", func() {
			resp, err := client.Get(srv.URL + "/run-json/" + strconv.FormatInt(runID, 10))
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldContainSubstring, "Hello_UBUNTU")
		})

		Convey("Invalid run ID", func() {
			w := httptest.NewRecorder()
			routerContext := &router.Context{
				Context: ctx,
				Writer:  w,
				Request: triciumtest.MakeGetRequest(nil),
				Params:  triciumtest.MakeParams("runId", "abc"),
			}
			runJSONHandler(routerContext)
			b, err := ioutil.ReadAll(w.Body)
			So(err, ShouldBeNil)
			So(w.Code, ShouldEqual, 400)
			So(string(b), ShouldContainSubstring, "failed to parse run ID")
		})

		Convey("Request not found", func() {
			w := httptest.NewRecorder()
			routerContext := &router.Context{
				Context: ctx,
				Writer:  w,
				Request: triciumtest.MakeGetRequest(nil),
				Params:  triciumtest.MakeParams("runId", "1234"),
			}
			runJSONHandler(routerContext)
			b, err := ioutil.ReadAll(w.Body)
			So(err, ShouldBeNil)
			So(w.Code, ShouldEqual, 404)
			So(string(b), ShouldContainSubstring, "failed to get AnalyzeRequest")
		})
	})
}

func TestRunPageHandler(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			next(c)
		}

		r := router.New()
		mw := router.NewMiddlewareChain(withTestingContext)
		mw = mw.Extend(templates.WithTemplates(&templates.Bundle{
			Loader: templates.AssetsLoader(map[string]string{
				"pages/run.html": "run page contents",
			}),
		}))
		r.GET("/run/:runId", mw, runPageHandler)
		srv := httptest.NewServer(r)
		client := &http.Client{}

		Convey("Successful request", func() {
			resp, err := client.Get(srv.URL + "/run/1234512345")
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "run page contents")
		})
	})
}
