// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"strings"
	"testing"

	"golang.org/x/net/context"

	"go.chromium.org/gae/impl/memory"

	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"
	"infra/monorail"
	"infra/monorail/monorailtest"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDescription(t *testing.T) {
	t.Parallel()

	Convey("Description", t, func() {
		c := context.Background()
		c = memory.Use(c)

		var actualMonorailReq *monorail.InsertIssueRequest
		monorailServer := &monorailtest.ServerMock{
			InsertIssueImpl: func(c context.Context, in *monorail.InsertIssueRequest) (*monorail.InsertIssueResponse, error) {
				actualMonorailReq = in
				return &monorail.InsertIssueResponse{Issue: &monorail.Issue{Id: 55}}, nil
			},
		}

		builder := &storage.Builder{
			ID: storage.BuilderID{
				Master:  "tryserver.chromium.linux",
				Builder: "linux_chromium_rel_ng",
			},
			LUCIBuildbucketBucket:  "luci.chromium.try",
			LUCIBuildbucketBuilder: "linux_chromium_rel_ng",
			OS: config.OS_LINUX,
			IssueID: storage.IssueID{
				Project: "chromium",
			},
		}

		issueID, err := CreateBuilderBug(c, monorailtest.NewClient(monorailServer), builder)
		So(err, ShouldBeNil)
		So(issueID, ShouldEqual, 55)

		expectedBugDescription := strings.TrimSpace(`
Migrate builder tryserver.chromium.linux:linux_chromium_rel_ng to LUCI.

Buildbot: https://ci.chromium.org/buildbot/tryserver.chromium.linux/linux_chromium_rel_ng
LUCI: https://ci.chromium.org/buildbucket/luci.chromium.try/linux_chromium_rel_ng

I will be posting updates on changes of the migration status.
For the latest status, see
https://app.example.com/masters/tryserver.chromium.linux/builders/linux_chromium_rel_ng
`)
		So(actualMonorailReq, ShouldResemble, &monorail.InsertIssueRequest{
			ProjectId: "chromium",
			SendEmail: true,
			Issue: &monorail.Issue{
				Status:      "Available",
				Summary:     "Migrate \"linux_chromium_rel_ng\" to LUCI",
				Description: expectedBugDescription,
				Components:  []string{"Infra>Platform"},
				Labels: []string{
					"Via-Luci-Migration",
					"Type-Task",
					"Pri-3",
					"Master-tryserver.chromium.linux",
					"Restrict-View-Google",
					"OS-LINUX",
				},
			},
		})
	})
}
