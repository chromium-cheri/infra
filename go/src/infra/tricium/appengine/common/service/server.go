// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"net/http"
	"strconv"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
)

// ServerAPI specifies the service API.
type ServerAPI interface {
	// Trigger triggers a server task.
	//
	// The provided worker isolate is used for the task. At completion,
	// the swarming service will publish a message, including the provided
	// user data, to the worker completion pubsub topic.
	Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, runId int64) (string, error)

	// Collect collects results for a swarming task with the provided ID.
	//
	// The task in question should be completed before this function is called and the
	// task should have isolated output.
	// The isolated output and exit code of the task are returned.
	Collect(c context.Context, serverURL, taskID string) (string, int64, error)
}

// swarmingTags generates tags to send when triggering tasks.
//
// These tags can be used later when querying tasks, so
// any attribute of a job that we may want to query or filter
// by could be added as a tag.
func swarmingTags(c context.Context, worker string, runID int64) []string {
	function, platform, err := track.ExtractFunctionPlatform(worker)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to split worker name: %s", worker)
		return nil
	}
	tags := []string{
		"function:" + function,
		"platform:" + platform,
		"run_id:" + strconv.FormatInt(runID, 10),
		"tricium:1",
	}
	// Add Gerrit details if applicable.
	request := &track.AnalyzeRequest{ID: runID}
	if err := ds.Get(c, request); err != nil {
		logging.WithError(err).Errorf(c, "failed to get request for run ID: %d", runID)
		return tags
	}
	if request.GerritProject != "" && request.GerritChange != "" {
		cl, patch := common.ExtractCLPatchSetNumbers(request.GitRef)
		tags = append(tags,
			"gerrit_project:"+request.GerritProject,
			"gerrit_change:"+request.GerritChange,
			"gerrit_cl_number:"+cl,
			"gerrit_patch_set:"+patch,
		)
	}
	return tags
}

// MockServerAPI mocks the ServerAPI interface for testing.
var MockServerAPI mockServerAPI

type mockServerAPI struct {
}

// Trigger is a mock function for the MockServerAPI.
//
// For any testing actually using the return value, create a new mock.
func (mockServerAPI) Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, runId int64) (string, error) {
	return "mockmockmock", nil
}

// Collect is a mock function for the MockServerAPI.
//
// For any testing actually using the return value, create a new mock.
func (mockServerAPI) Collect(c context.Context, serverURL string, taskID string) (string, int64, error) {
	return "mockmockmock", 0, nil
}

func getOAuthClient(c context.Context) (*http.Client, error) {
	// Note: "https://www.googleapis.com/auth/userinfo.email" is the default
	// scope used by GetRPCTransport(AsSelf). Use auth.WithScopes(...) option to
	// override.
	t, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t}, nil
}
