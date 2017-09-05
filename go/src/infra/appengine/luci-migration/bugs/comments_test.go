// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"testing"

	"golang.org/x/net/context"

	"infra/appengine/luci-migration/storage"
	"infra/monorail"
	"infra/monorail/monorailtest"

	"strings"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
)

func TestPostComment(t *testing.T) {
	t.Parallel()

	Convey("PostComment", t, func() {
		c := context.Background()
		c = memory.UseWithAppID(c, "luci-migration")

		var actualInsertCommentReq *monorail.InsertCommentRequest
		monorailServer := &monorailtest.ServerMock{
			InsertCommentImpl: func(c context.Context, in *monorail.InsertCommentRequest) (*monorail.InsertCommentResponse, error) {
				actualInsertCommentReq = in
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

			So(actualInsertCommentReq, ShouldResemble, &monorail.InsertCommentRequest{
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
			So(actualInsertCommentReq.Comment.Updates.Labels, ShouldResemble, []string{"-MigrationStatus-WAI"})
		})
	})
}
