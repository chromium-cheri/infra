// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"encoding/json"
	"fmt"
	"strconv"

	bb "go.chromium.org/luci/buildbucket"
	bbproto "go.chromium.org/luci/buildbucket/proto"
	bbapi "go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	"go.chromium.org/luci/common/logging"

	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
)

const (
	buildbucketBasePath = "/_ah/buildbucket/v1/"
)

// BuildbucketServer implements the ServerAPI for the buildbucket service.
var BuildbucketServer buildbucketServer

type buildbucketServer struct {
}

// Trigger implements the TaskServerAPI.
func (s buildbucketServer) Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, tags []string) (*TriggerResult, error) {
	buildbucketService, err := getBuildBucketService(c, serverURL)
	if err != nil {
		return nil, err
	}

	// Prepare recipe details.
	var recipe *admin.Worker_Recipe
	switch wi := worker.Impl.(type) {
	case *admin.Worker_Recipe:
		recipe = wi
	case *admin.Worker_Cmd, nil:
		return nil, fmt.Errorf("buildbucket client function must be a recipe: %v", err)
	default:
		return nil, fmt.Errorf("unset worker type in buildbucket client: %v", err)
	}

	// Prepare swarming overrides.
	parameters := map[string]interface{}{
		"swarming": map[string]interface{}{
			"hostname": serverURL,
			"override_builder_cfg": map[string]interface{}{
				"dimensions": worker.Dimensions,
				"recipe":     recipe,
			},
		},
	}
	parameters_json, err := json.Marshal(parameters)
	if err != nil {
		return nil, fmt.Errorf("could not marshal recipe into JSON: %v", err)
	}

	pubsubTopic := topic(c)
	req := &bbapi.ApiPutRequestMessage{
		PubsubCallback: &bbapi.ApiPubSubCallbackMessage{
			Topic:    pubsubTopic,
			UserData: pubsubUserdata,
		},
		Tags:           tags,
		ParametersJson: string(parameters_json),
	}

	res, err := buildbucketService.Put(req).Context(c).Do()
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to trigger buildbucket build")
		return nil, fmt.Errorf("failed to trigger buildbucket build: %v", err)
	}

	resJSON, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		logging.WithError(err).Errorf(c, "could not marshal JSON response")
		return nil, fmt.Errorf("could not marshal JSON response: %v", err)
	}
	logging.Infof(c, "scheduled new build: %s", resJSON)
	return &TriggerResult{strconv.FormatInt(res.Build.Id, 10)}, nil
}

// Collect implements the TaskServerAPI.
func (s buildbucketServer) Collect(c context.Context, serverURL, taskID string) (*CollectResult, error) {
	buildID, err := strconv.ParseInt(taskID, 10, 64)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to parse build id")
		return nil, fmt.Errorf("failed to parse build id: %v", err)
	}

	buildbucketService, err := getBuildBucketService(c, serverURL)
	if err != nil {
		return nil, err
	}

	// Collect result
	res, err := buildbucketService.Get(buildID).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to collect results for buildbucket task (id: %s): %v", taskID, err)
	}

	// Extract build information
	build, err := bb.BuildToV2(res.Build)
	if err != nil {
		return nil, fmt.Errorf("failed to extract build from result: %v", err)
	}

	var result *CollectResult
	if build.Status == bbproto.Status_SCHEDULED || build.Status == bbproto.Status_STARTED {
		result.State = "PENDING"
		return result, nil
	}
	result.State = "COMPLETED"

	if build.Status != bbproto.Status_SUCCESS {
		logging.Infof(c, "Buildbucket task failed, reason: %s, task id: %s", res.Build.FailureReason, taskID)
		result.ExitCode = 1
		return result, nil
	}
	result.ExitCode = 0
	if build.Output != nil && build.Output.Properties != nil && build.Output.Properties.Fields != nil {
		if val, ok := build.Output.Properties.Fields["comments"]; ok {
			result.BuildbucketOutput = val.GetStringValue()
		}
	}
	return result, nil
}

func getBuildBucketService(c context.Context, serverURL string) (*bbapi.Service, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client")
		return nil, fmt.Errorf("failed to create oauth client: %v", err)
	}
	buildbucketService, err := bbapi.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create buildbucket client")
		return nil, fmt.Errorf("failed to create buildbucket client: %v", err)
	}

	buildbucketService.BasePath = fmt.Sprintf("%s%s", serverURL, buildbucketBasePath)
	return buildbucketService, nil
}
