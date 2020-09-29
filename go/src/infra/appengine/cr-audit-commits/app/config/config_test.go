// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/router"

	cpb "infra/appengine/cr-audit-commits/app/proto"

	. "github.com/smartystreets/goconvey/convey"
)

func TestMiddleware(t *testing.T) {
	Convey("loads config and updates context", t, func() {
		c := memory.Use(context.Background())
		c = getConfigTestingContext(c, sampleValidRefConfig)

		Middleware(&router.Context{Context: c}, func(c *router.Context) {
			refConfig := Get(c.Context).RefConfigs["fakeproject"]
			So(refConfig.GerritHost, ShouldEqual, "new.googlesource.com")
			So(refConfig.GerritRepo, ShouldEqual, "new")

			accountRules := refConfig.Rules["manual-changes"]
			So(accountRules.Account, ShouldEqual, "*")
			_, ok := accountRules.Rules[0].Rule.(*cpb.Rule_AcknowledgeMerge)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[1].Rule.(*cpb.Rule_AutoCommitsPerDay)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[2].Rule.(*cpb.Rule_AutoRevertsPerDay)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[3].Rule.(*cpb.Rule_ChangeReviewed)
			So(ok, ShouldEqual, true)
			So(accountRules.Rules[3].GetChangeReviewed(), ShouldResemble, &cpb.ChangeReviewed{
				Robots: []string{"robot0@example.com", "robot1@example.com"},
			})
			_, ok = accountRules.Rules[4].Rule.(*cpb.Rule_CulpritAge)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[5].Rule.(*cpb.Rule_CulpritInBuild)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[6].Rule.(*cpb.Rule_FailedBuildIsAppropriateFailure)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[7].Rule.(*cpb.Rule_OnlyCommitsOwnChange)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Rules[8].Rule.(*cpb.Rule_OnlyMergeApprovedChange)
			So(ok, ShouldEqual, true)
			So(accountRules.Rules[8].GetOnlyMergeApprovedChange(), ShouldResemble, &cpb.OnlyMergeApprovedChange{
				AllowedUsers:  []string{"user0@example.com"},
				AllowedRobots: []string{"robot0@example.com"},
			})
			_, ok = accountRules.Rules[9].Rule.(*cpb.Rule_OnlyModifiesFilesAndDirsRule)
			So(ok, ShouldEqual, true)
			So(accountRules.Rules[9].GetOnlyModifiesFilesAndDirsRule(), ShouldResemble, &cpb.OnlyModifiesFilesAndDirsRule{
				Name:  "OnlyModifiesReleaseFiles",
				Files: []string{"filea", "fileb"},
				Dirs:  []string{"dira"},
			})
			_, ok = accountRules.Rules[10].Rule.(*cpb.Rule_RevertOfCulprit)
			So(ok, ShouldEqual, true)
			_, ok = accountRules.Notifications[0].Notification.(*cpb.Notification_CommentOrFileMonorailIssue)
			So(ok, ShouldEqual, true)
			So(accountRules.Notifications[0].GetCommentOrFileMonorailIssue(), ShouldResemble, &cpb.CommentOrFileMonorailIssue{
				Components: []string{"Test>Component"},
				Labels:     []string{"CommitLog-Audit-Violation", "TBR-Violation"},
			})
			So(GetConfigRevision(c.Context), ShouldNotEqual, "")
		})
	})
}
