// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	ds "go.chromium.org/gae/service/datastore"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"

	"infra/tricium/api/v1"
	trit "infra/tricium/appengine/common/testing"
	"infra/tricium/appengine/common/track"
)

func TestFormRequests(t *testing.T) {
	Convey("Test Environment", t, func() {
		project := "test-project"
		gitRef := "ref/test"
		paths := []string{
			"README.md",
			"README2.md",
		}

		Convey("Form request", func() {
			v := url.Values{}

			Convey("Is successfully parsed when complete", func() {
				v.Set("Project", project)
				v.Set("GitRef", gitRef)
				v["Path[]"] = paths
				sr, err := parseRequestForm(&http.Request{Form: v})
				So(err, ShouldBeNil)
				So(sr.Project, ShouldEqual, project)
				So(sr.GitRef, ShouldEqual, gitRef)
				So(len(sr.Paths), ShouldEqual, len(paths))
				for k, p := range paths {
					So(sr.Paths[k], ShouldEqual, p)
				}
			})

			Convey("Fails with missing project", func() {
				v.Set("GitRef", gitRef)
				v["Path[]"] = paths
				_, err := parseRequestForm(&http.Request{Form: v})
				So(err, ShouldNotBeNil)
			})

			Convey("Fails with missing Git ref", func() {
				v.Set("Project", project)
				v["Path[]"] = paths
				_, err := parseRequestForm(&http.Request{Form: v})
				So(err, ShouldNotBeNil)
			})

			Convey("Fails with missing paths", func() {
				v.Set("Project", project)
				v.Set("GitRef", gitRef)
				_, err := parseRequestForm(&http.Request{Form: v})
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestRunPageHandler(t *testing.T) {
	Convey("Test Environment", t, func() {

		tt := &trit.Testing{}
		ctx := tt.Context()

		var runID int64 = 4321

		// Add completed request.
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
		functionName := "Hello"
		run := &track.WorkflowRun{
			ID:        1,
			Parent:    requestKey,
			Functions: []string{functionName},
		}
		So(ds.Put(ctx, run), ShouldBeNil)
		runKey := ds.KeyForObj(ctx, run)
		So(ds.Put(ctx, &track.WorkflowRunResult{
			ID:     1,
			Parent: runKey,
			State:  tricium.State_SUCCESS,
		}), ShouldBeNil)
		platform := tricium.Platform_UBUNTU
		functionKey := ds.NewKey(ctx, "FunctionRun", functionName, 0, runKey)
		workerName := functionName + "_UBUNTU"
		So(ds.Put(ctx, &track.FunctionRun{
			ID:      functionName,
			Parent:  runKey,
			Workers: []string{workerName},
		}), ShouldBeNil)
		So(ds.Put(ctx, &track.FunctionRunResult{
			ID:     1,
			Parent: functionKey,
			State:  tricium.State_SUCCESS,
		}), ShouldBeNil)
		workerKey := ds.NewKey(ctx, "WorkerRun", workerName, 0, functionKey)
		worker := &track.WorkerRun{
			ID:       workerName,
			Parent:   functionKey,
			Platform: platform,
		}
		So(ds.Put(ctx, worker), ShouldBeNil)
		workerKey = ds.KeyForObj(ctx, worker)
		So(ds.Put(ctx, &track.WorkerRunResult{
			ID:          1,
			Parent:      workerKey,
			Function:    functionName,
			Platform:    tricium.Platform_UBUNTU,
			State:       tricium.State_SUCCESS,
			NumComments: 1,
		}), ShouldBeNil)

		Convey("Successful request", func() {
			w := httptest.NewRecorder()
			routerContext := &router.Context{
				Context: ctx,
				Writer:  w,
				Request: trit.MakeGetRequest(),
				Params:  trit.MakeParams("runId", strconv.FormatInt(runID, 10)),
			}
			runPageHandler(routerContext)
			r, err := ioutil.ReadAll(w.Body)
			So(err, ShouldBeNil)
			body := string(r)
			So(w.Code, ShouldEqual, 200)
			So(body, ShouldNotContainSubstring, "failed")
		})

		Convey("Invalid run ID", func() {
			w := httptest.NewRecorder()
			routerContext := &router.Context{
				Context: ctx,
				Writer:  w,
				Request: trit.MakeGetRequest(),
				Params:  trit.MakeParams("runId", "abc"),
			}
			runPageHandler(routerContext)
			r, err := ioutil.ReadAll(w.Body)
			So(err, ShouldBeNil)
			body := string(r)
			So(w.Code, ShouldEqual, 400)
			So(body, ShouldContainSubstring, "failed to parse run ID")
		})

		Convey("Request not found", func() {
			w := httptest.NewRecorder()
			routerContext := &router.Context{
				Context: ctx,
				Writer:  w,
				Request: trit.MakeGetRequest(),
				Params:  trit.MakeParams("runId", "1234"),
			}
			runPageHandler(routerContext)
			r, err := ioutil.ReadAll(w.Body)
			So(err, ShouldBeNil)
			body := string(r)
			So(w.Code, ShouldEqual, 404)
			So(body, ShouldContainSubstring, "failed to get AnalyzeRequest")
		})
	})
}

func templatesMiddleware() router.Middleware {
	return templates.WithTemplates(&templates.Bundle{
		Loader:    templates.FileSystemLoader("templates"),
		DebugMode: info.IsDevAppServer,
		FuncMap:   template.FuncMap{},
	})
}
