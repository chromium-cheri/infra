// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"strings"
	"testing"

	"golang.org/x/net/context"

	"go.chromium.org/gae/impl/memory"

	"infra/appengine/luci-migration/storage"
	"infra/monorail"
	"infra/monorail/monorailtest"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPostComment(t *testing.T) {
	t.Parallel()

	Convey("PostComment", t, func() {
		c := context.Background()
		c = memory.UseWithAppID(c, "luci-migration")

		var actualMonorailReq *monorail.InsertCommentRequest
		monorailServer := &monorailtest.ServerMock{
			InsertCommentImpl: func(c context.Context, in *monorail.InsertCommentRequest) (*monorail.InsertCommentResponse, error) {
				actualMonorailReq = in
				return &monorail.InsertCommentResponse{}, nil
			},
		}

		builder := &storage.Builder{
			ID: storage.BuilderID{
				Master:  "tryserver.chromium.linux",
				Builder: "linux_chromium_rel_ng",
			},
			IssueID: storage.IssueID{
				Hostname: "monorail.example.com",
				Project:  "chromium",
				ID:       54,
			},
			Migration: storage.BuilderMigration{
				Status:      storage.StatusLUCIWAI,
				Correctness: 1.0,
				Speed:       0.9,
			},
		}

		Convey("WAI", func() {
			err := postComment(c, monorailtest.NewClient(monorailServer), builder)
			So(err, ShouldBeNil)

			So(actualMonorailReq, ShouldResemble, &monorail.InsertCommentRequest{
				Issue: &monorail.IssueRef{
					ProjectId: "chromium",
					IssueId:   54,
				},
				Comment: &monorail.InsertCommentRequest_Comment{
					Content: strings.TrimSpace(
						`Status changed to "LUCI WAI" (correctness 100%, speed 90%)
For the latest status, see https://luci-migration.example.com/masters/tryserver.chromium.linux/builders/linux_chromium_rel_ng`),
					Updates: &monorail.Update{
						Labels: []string{"MigrationStatus-WAI"},
					},
				},
			})
		})
		Convey("Not WAI", func() {
			builder.Migration.Status = storage.StatusLUCINotWAI
			err := postComment(c, monorailtest.NewClient(monorailServer), builder)
			So(err, ShouldBeNil)
			So(actualMonorailReq.Comment.Updates.Labels, ShouldResemble, []string{"-MigrationStatus-WAI"})
		})
	})
}
