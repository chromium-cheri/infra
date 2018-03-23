// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package bugs

import (
	"testing"

	"golang.org/x/net/context"

	"go.chromium.org/gae/impl/memory"

	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"
	"infra/monorail"
	"infra/monorail/monorailtest"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetStatus(t *testing.T) {
	t.Parallel()

	Convey("GetStatus", t, func() {
		c := context.Background()
		c = memory.Use(c)
		c = config.Use(c, &config.Config{
			Masters: []*config.Master{
				{
					Name:       "tryserver.chromium.linux",
					LuciBucket: "luci.chromium.try",
				},
			},
		})

		var actualIssueReq *monorail.GetIssueRequest
		server := &monorailtest.ServerMock{
			GetIssueImpl: func(c context.Context, in *monorail.GetIssueRequest) (*monorail.Issue, error) {
				actualIssueReq = in
				return &monorail.Issue{Id: in.Issue.IssueId, Status: "Available"}, nil
			},
		}
		client := ForwardingFactory(server)

		builder := &storage.Builder{
			ID: storage.BuilderID{
				Master:  "tryserver.chromium.linux",
				Builder: "linux_chromium_rel_ng",
			},
			OS: config.OS_LINUX,
			IssueID: storage.IssueID{
				Project: "chromium",
			},
		}

		builder.IssueID.ID = 54
		status, err := GetStatus(c, client, builder)
		So(err, ShouldBeNil)
		So(status, ShouldEqual, "Available")
		So(actualIssueReq, ShouldResemble, &monorail.GetIssueRequest{
			Issue: &monorail.IssueRef{
				ProjectId: "chromium",
				IssueId:   54,
			},
		})
	})
}
