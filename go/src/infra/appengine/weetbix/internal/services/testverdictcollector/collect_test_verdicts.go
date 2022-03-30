// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictcollector

import (
	"context"

	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/server/tq"

	"infra/appengine/weetbix/internal/tasks/taskspb"
)

const (
	taskClass = "test-verdict-collection"
	queue     = "test-verdict-collection"
)

// RegisterTaskClass registers the task class for tq dispatcher.
func RegisterTaskClass() {
	tq.RegisterTaskClass(tq.TaskClass{
		ID:        taskClass,
		Prototype: &taskspb.CollectTestResults{},
		Queue:     queue,
		Kind:      tq.NonTransactional,
		Handler: func(ctx context.Context, payload proto.Message) error {
			task := payload.(*taskspb.CollectTestResults)
			return collectTestResults(ctx, task)
		},
	})
}

// Schedule enqueues a task to get all the test results from an invocation,
// group them into test verdicts, and save them to the TestVerdicts table.
func Schedule(ctx context.Context, task *taskspb.CollectTestVerdicts) error {
	return tq.AddTask(ctx, &tq.Task{
		Title:   task.GetResultdb().GetInvocation().Name,
		Payload: task,
	})
}

func collectTestResults(ctx context.Context, task *taskspb.CollectTestResults) error {
	// TODO(crbug.com/1266759): query ResultDB and collects the test results to
	// the TestVerdicts table.
	return nil
}
