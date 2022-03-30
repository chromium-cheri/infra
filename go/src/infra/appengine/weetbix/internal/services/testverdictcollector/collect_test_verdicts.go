// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictcollector

import (
	"context"

	"google.golang.org/protobuf/proto"

	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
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
func Schedule(ctx context.Context, inv *rdbpb.Invocation, rdbHost string, isPreSubmit, contributedToCLSubmission bool) error {
	return tq.AddTask(ctx, &tq.Task{
		Title: inv.Name,
		Payload: &taskspb.CollectTestVerdicts{
			Resultdb: &taskspb.ResultDB{
				Invocation: inv,
				Host:       rdbHost,
			},
			IsPreSubmit:               isPreSubmit,
			ContributedToClSubmission: contributedToCLSubmission,
		},
	})
}

func collectTestResults(ctx context.Context, task *taskspb.CollectTestResults) error {
	// TODO(crbug.com/1266759): query ResultDB and collects the test results to
	// the TestVerdicts table.
	return nil
}
