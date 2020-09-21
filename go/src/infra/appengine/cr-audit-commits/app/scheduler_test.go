// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/router"

	"infra/appengine/cr-audit-commits/app/config"
	"infra/appengine/cr-audit-commits/app/fakecloudtasks"
	"infra/appengine/cr-audit-commits/app/rules"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"

	. "github.com/smartystreets/goconvey/convey"
)

// Remaining cases that can fail, which we probably want to verify:
// DynamicRefFunction call fails.
// Datastore RepoState fetch fails.

func TestScheduler(t *testing.T) {
	Convey("Scheduler", t, func() {
		ctx := memory.Use(context.Background())
		w := &httptest.ResponseRecorder{}
		c := &router.Context{Context: ctx, Writer: w}

		// Nil out DynamicRefFunctions so the Schedule call doesn't try to actually
		// make network calls to them.
		for _, cfg := range config.GetRuleMap() {
			cfg.DynamicRefFunction = nil
		}

		config.GetRuleMap()["new-repo"] = &rules.RefConfig{
			BaseRepoURL:    "https://new.googlesource.com/new.git",
			GerritURL:      "https://new-review.googlesource.com",
			BranchName:     "master",
			StartingCommit: "000000",
			Rules: map[string]rules.AccountRules{"rules": {
				Account: "new@test.com",
				Rules: []rules.Rule{
					rules.DummyRule{
						Name: "DummyRule",
						Result: &rules.RuleResult{
							RuleName:         "Dummy rule",
							RuleResultStatus: rules.RulePassed,
							Message:          "",
							MetaData:         "",
						},
					},
				},
			}},
		}

		Convey("CreateTask fails", func() {
			fakeCloudTasks := &fakecloudtasks.Server{
				CreateTaskError: fmt.Errorf("default error for testing"),
			}
			fakeServerAddr, fakeServer, err := fakecloudtasks.StartServer(ctx, fakeCloudTasks)
			defer fakeServer.Stop()
			So(err, ShouldBeNil)

			tasksClient, err := fakecloudtasks.NewClient(ctx, fakeServerAddr)
			So(err, ShouldBeNil)

			sched := &scheduler{
				newCloudTasksClient: func(ctx context.Context) (*cloudtasks.Client, error) {
					return tasksClient, nil
				},
			}
			sched.Schedule(c)
			So(w.Code, ShouldEqual, http.StatusInternalServerError)
		})

		Convey("CreateTask succeeds", func() {
			fakeCloudTasks := &fakecloudtasks.Server{
				CreateTaskResponse: &taskspb.Task{},
			}
			fakeServerAddr, fakeServer, err := fakecloudtasks.StartServer(ctx, fakeCloudTasks)
			defer fakeServer.Stop()
			So(err, ShouldBeNil)

			tasksClient, err := fakecloudtasks.NewClient(ctx, fakeServerAddr)
			So(err, ShouldBeNil)

			sched := &scheduler{
				newCloudTasksClient: func(ctx context.Context) (*cloudtasks.Client, error) {
					return tasksClient, nil
				},
			}
			sched.Schedule(c)
			So(w.Code, ShouldEqual, http.StatusOK)
		})
	})
}
