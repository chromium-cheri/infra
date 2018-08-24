// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	ds "go.chromium.org/gae/service/datastore"
	tq "go.chromium.org/gae/service/taskqueue"

	"google.golang.org/api/pubsub/v1"

	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/triciumtest"
)

var (
	msg = &pubsub.PubsubMessage{
		MessageId:   "58708071417623",
		PublishTime: "2017-02-28T19:39:28.104Z",
		Data:        "eyJ0YXNrX2lkIjoiMzQ5ZjBkODQ5MjI3Y2QxMCIsInVzZXJkYXRhIjoiQ0lDQWdJQ0E2TjBLRWdkaFltTmxaR1puR2hoSVpXeHNiMTlWWW5WdWRIVXhOQzR3TkY5NE9EWXROalE9In0=",
	}
	taskID = "349f0d849227cd10" // matches the above pubsub message
	msg_bb = &pubsub.PubsubMessage{
		MessageId:   "58708071417623",
		PublishTime: "2017-02-28T19:39:28.104Z",
		Data:        "eyJidWlsZCI6eyJpZCI6MTIzNH0sInVzZXJkYXRhIjoiQ0lDQWdJQ0E2TjBLRWdkaFltTmxaR1puR2hoSVpXeHNiMTlWWW5WdWRIVXhOQzR3TkY5NE9EWXROalE9In0=",
	}
	buildID = 1234 // matches the above pubsub message
	runID   = 6042091272536064
)

func TestDecodePubsubMessage(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()
		Convey("Decodes pubsub message without error", func() {
			_, _, _, err := decodePubsubMessage(ctx, msg)
			So(err, ShouldBeNil)
		})
	})
}

type b struct {
	ID int64 `json:"id"`
}

type pa struct {
	Build               b      `json:"build"`
	TaskID              string `json:"task_id"`
	Userdata            string `json:"userdata"`
	BuildbucketUserdata string `json:"user_data"`
}

func TestHandlePubSubMessage(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()
		Convey("Enqueues collect task", func() {
			So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.DriverQueue]), ShouldEqual, 0)
			received := &ReceivedPubSubMessage{ID: fmt.Sprintf("%s:%d", taskID, runID)}
			So(ds.Get(ctx, received), ShouldEqual, ds.ErrNoSuchEntity)
			err := handlePubSubMessage(ctx, msg)
			So(err, ShouldBeNil)
			So(ds.Get(ctx, received), ShouldBeNil)
			So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.DriverQueue]), ShouldEqual, 1)
		})
		Convey("Enqueues buildbucket collect task", func() {
			So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.DriverQueue]), ShouldEqual, 0)
			received := &ReceivedPubSubMessage{ID: fmt.Sprintf("%d:%d", buildID, runID)}
			So(ds.Get(ctx, received), ShouldEqual, ds.ErrNoSuchEntity)
			err := handlePubSubMessage(ctx, msg_bb)
			So(err, ShouldBeNil)
			So(ds.Get(ctx, received), ShouldBeNil)
			So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.DriverQueue]), ShouldEqual, 1)
		})
		Convey("Avoids duplicate processing", func() {
			So(handlePubSubMessage(ctx, msg), ShouldBeNil)
			So(handlePubSubMessage(ctx, msg), ShouldBeNil)
			So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.DriverQueue]), ShouldEqual, 1)
		})
	})
}
