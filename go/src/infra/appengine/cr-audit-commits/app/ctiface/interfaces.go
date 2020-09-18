// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ctiface provides a set of interfaces for the types in package
// google.golang.org/genproto/googleapis/cloud/tasks/v2
// You can use these to create test doubles.
// You must embed these interfaces to implement them:
//
//    type ClientMock struct {
//        ctiface.Client
//        ...
//    }
//
// This ensures that your implementations will not break when methods are added
// to the interfaces.
package ctiface

import (
	"context"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	gax "github.com/googleapis/gax-go/v2"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"
)

// Client matches methods we wish to call on cloudtasks.Client.
type Client interface {
	CreateTask(context.Context, *taskspb.CreateTaskRequest, ...gax.CallOption) (*taskspb.Task, error)
	Close() error
	// TODO: add other methods to this type as they are needed.

	embedToIncludeNewMethods()
}

type (
	client struct{ *cloudtasks.Client }
)

func (c client) embedToIncludeNewMethods() {}

func (c client) CreateTask(ctx context.Context, req *taskspb.CreateTaskRequest, opts ...gax.CallOption) (*taskspb.Task, error) {
	return c.Client.CreateTask(ctx, req, opts...)
}

func (c client) Close() error {
	return c.Client.Close()
}

// AdaptClient adapts a cloudtasks.Client so that it satisfies the Client
// interface.
func AdaptClient(c *cloudtasks.Client) Client {
	return client{c}
}
