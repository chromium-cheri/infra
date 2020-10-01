// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/tq"
	"go.chromium.org/luci/server/tq/tqtesting"

	"infra/appengine/cr-audit-commits/app/rules"
	"infra/appengine/cr-audit-commits/app/taskpb"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

// Remaining cases that can fail, which we probably want to verify:
// DynamicRefFunction call fails.
// Datastore RepoState fetch fails.

func TestScheduler(t *testing.T) {
	Convey("Scheduler", t, func() {
		// Mock global configuration.
		expectedRuleMap := map[string]*rules.RefConfig{
			"new-repo": {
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
			},
		}
		configGetOld := configGet
		configGet = func(context.Context) map[string]*rules.RefConfig {
			return expectedRuleMap
		}
		defer func() {
			configGet = configGetOld
		}()

		Convey("CreateTask fails", func() {
			appServer := &app{
				opts: &server.Options{},
			}

			ctx, sched := tq.TestingContext(memory.Use(context.Background()), nil)
			w := &httptest.ResponseRecorder{}
			c := &router.Context{Context: ctx, Writer: w}

			var succeeded tqtesting.TaskList
			// Can tweak it more, if necessary.
			sched.TaskSucceeded = tqtesting.TasksCollector(&succeeded)
			sched.TaskFailed = func(ctx context.Context, task *tqtesting.Task) { panic("should not fail") }

			appServer.Schedule(c)

			// Simulate the Cloud Tasks run loop until there's no more pending or
			// executing tasks left
			sched.Run(ctx, tqtesting.StopWhenDrained())

			// This fails, because the call to tq.AddTask in scheduler.go doesn't return an error in this
			// setup. It is not clear to me how to make it do that for testing.
			So(w.Code, ShouldEqual, http.StatusInternalServerError)
		})

		Convey("CreateTask succeeds", func() {
			appServer := &app{
				opts: &server.Options{},
			}

			ctx, sched := tq.TestingContext(memory.Use(context.Background()), nil)
			w := &httptest.ResponseRecorder{}
			c := &router.Context{Context: ctx, Writer: w}

			var succeeded tqtesting.TaskList
			// Can tweak it more, if necessary.
			sched.TaskSucceeded = tqtesting.TasksCollector(&succeeded)
			sched.TaskFailed = func(ctx context.Context, task *tqtesting.Task) { panic("should not fail") }

			appServer.Schedule(c)

			// Simulate the Cloud Tasks run loop until there's no more pending or
			// executing tasks left
			sched.Run(ctx, tqtesting.StopWhenDrained())

			So(w.Code, ShouldEqual, http.StatusOK)
			So(succeeded.Payloads(), ShouldResembleProto, []*taskpb.AuditTask{
				{RepoUrl: "https://new.googlesource.com/new.git/+/master"},
			})
		})
	})
}
