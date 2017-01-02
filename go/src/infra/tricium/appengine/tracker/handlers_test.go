// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tracker

import (
	"testing"

	ds "github.com/luci/gae/service/datastore"

	. "github.com/smartystreets/goconvey/convey"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
	trit "infra/tricium/appengine/common/testing"
)

type mockConfigProvider struct {
}

func (*mockConfigProvider) readConfig(project string) (*admin.Workflow, error) {
	return &admin.Workflow{
		Workers: []*admin.Worker{
			{
				Name:  "ClangIsolator_Ubuntu14.04-x86-64",
				Needs: tricium.Data_FILES,
			},
			{
				Name:  "ClangIsolator_Windows-7-SP1-x86-64",
				Needs: tricium.Data_FILES,
			},
			{
				Name:  "GitFileIsolator_Ubuntu14.04-x86-64",
				Needs: tricium.Data_GIT_FILE_DETAILS,
				Next: []string{
					"ClangIsolator_Ubuntu14.04-x86-64",
					"ClangIsolator_Windows-7-SP1-x86-64",
				},
			},
		},
	}, nil
}

func TestTrackRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		runID := 123456789
		run := &track.Run{
			ID:    runID,
			State: track.Pending,
		}
		err := ds.Put(ctx, run)
		So(err, ShouldBeNil)

		Convey("Workflow launched request", t, func() {
			tr := &pipeline.TrackRequest{
				RunID: runId,
				Kind:  pipeline.TrackWorkflowLaunched,
			}
			err := handleWorkflowLaunched(ctx, tr, &mockConfigProvider{})
			So(err, ShouldBeNil)

			Convey("Marks run as launched", t, func() {
				So(run.State, ShouldEqual, track.Launched)
			})
			// TODO(emso): tracking entries for analyzers and workers are added
		})

		Convey("Worker launched request", t, func() {
			tr := &pipeline.TrackRequest{
				RunID:  runId,
				Kind:   pipeline.TrackWorkerLaunched,
				Worker: "GitFileIsolator_Ubuntu14.04-x86-64",
			}
			err := handleWorkerLaunched(ctx, tr)
			So(err, ShouldBeNil)
			// TODO(emso): worker and analyzer is marked as launched.
		})

		Convey("Worker done request", t, func() {
			tr := &pipeline.TrackRequest{
				RunID:  runId,
				Kind:   pipeline.TrackWorkerDone,
				Worker: "GitFileIsolator_Ubuntu14.04-x86-64",
			}
			err := handleWorkerDone(ctx, tr)
			So(err, ShouldBeNil)
			// TODO(emso): worker and analyzer is marked as done.
		})
	})
}
