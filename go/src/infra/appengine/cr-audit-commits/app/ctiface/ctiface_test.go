// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctiface

import (
	"context"
	"testing"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	gax "github.com/googleapis/gax-go/v2"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"

	. "github.com/smartystreets/goconvey/convey"
)

type recordingClient struct {
	Client
	calls int
}

func (rc *recordingClient) CreateTask(ctx context.Context, req *taskspb.CreateTaskRequest, opts ...gax.CallOption) (*taskspb.Task, error) {
	rc.calls++
	return rc.Client.CreateTask(ctx, req, opts...)
}

func TestAdapter(t *testing.T) {
	Convey("Adapter", t, func() {
		ctx := context.Background()
		Convey("CreateTask", func() {
			c, err := cloudtasks.NewClient(ctx)
			So(err, ShouldBeNil)

			client := AdaptClient(c)
			rc := recordingClient{client, 0}
			_, _ = rc.CreateTask(ctx, nil)
			So(rc.calls, ShouldEqual, 1)
		})
	})
}
