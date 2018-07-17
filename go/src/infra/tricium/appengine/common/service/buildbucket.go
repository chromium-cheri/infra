// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"encoding/json"
	"fmt"
	"strconv"
  
	"go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	"go.chromium.org/luci/common/logging"

	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
)

const (
	buildbucketBasePath      = "/_ah/buildbucket/v1/"
)

// BuildbucketServer implements the ServerAPI for the buildbucket service.
var BuildbucketServer buildbucketServer

type buildbucketServer struct {
}

// Trigger implements the ServerAPI.
func (s buildbucketServer) Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, runId int64) (string, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client")
		return "", fmt.Errorf("failed to create oauth client: %v", err)
	}
	buildbucketService, err := buildbucket.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create buildbucket client")
		return "", fmt.Errorf("failed to create buildbucket client: %v", err)
	}
	
	// Prepare recipe details.
	var recipe *admin.Worker_Recipe
	switch wi := worker.Impl.(type) {
	case *admin.Worker_Recipe:
		recipe = wi
	case *admin.Worker_Cmd, nil:
		return "", fmt.Errorf("buildbucket client function must be a recipe: %v", err)
	default:
		return "", fmt.Errorf("unset worker type in buildbucket client: %v", err)
	}

	// Prepare swarming overrides.
	parameters := map[string]interface{}{
		"swarming": map[string]interface{}{
			"hostname": serverURL,
			"override_builder_cfg": map[string]interface{}{
				"dimensions": worker.Dimensions,
				"recipe": recipe,
			},
		},
	}
	parameters_json, err := json.Marshal(parameters)
	if err != nil {
		return "", fmt.Errorf("could not marshal recipe into JSON: %v", err)
	}

	tags := swarmingTags(c, worker.Name, runId)
	pubsubTopic := common.Topic(c)
	req := &buildbucket.ApiPutRequestMessage{
		PubsubCallback: &buildbucket.ApiPubSubCallbackMessage {
				Topic: 		pubsubTopic,
				UserData: pubsubUserdata,
			},
		Tags:           tags,
		ParametersJson: string(parameters_json),
	}

	res, err := buildbucketService.Put(req).Context(c).Do()
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to trigger buildbucket build")
		return "", fmt.Errorf("failed to trigger buildbucket build: %v", err)
	}

	resJSON, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		logging.WithError(err).Errorf(c, "could not marshal JSON response")
		return "", fmt.Errorf("could not marshal JSON response: %v", err)
	}
	logging.Infof(c, "scheduled new build: %s", resJSON)
	return strconv.FormatInt(res.Build.Id, 10), nil
}

// Collect implements the ServerAPI.
func (s buildbucketServer) Collect(c context.Context, serverURL, taskID string) (string, int64, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client")
		return "", 1,  fmt.Errorf("failed to create oauth client: %v", err)
	}
	
	buildbucketService, err := buildbucket.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create buildbucket client")
		return "", 1, fmt.Errorf("failed to create buildbucket client: %v", err)
	}
	buildID, err := strconv.ParseInt(taskID, 10, 64)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to parse build id")
		return "", 1, fmt.Errorf("failed to parse build id: %v", err)
	}
	res, err := buildbucketService.Get(buildID).Do()
	if err != nil {
		return "", 0, fmt.Errorf("failed to collect results for buildbucket task (id: %s): %v", taskID, err)
	}
	if res.Build.Status == "COMPLETED" {
		// How does one collect the appropriate data?
	}
	if res.Build.Result == "FAILURE" {
		logging.Infof(c, "Buildbucket task failed, reason: %s, task id: %s", res.Build.FailureReason, taskID)
		return "", 1, nil
	}
	if res.Build.Result == "CANCELED" {
		if res.Build.CancelationReason == "TIMEOUT" {
			logging.Infof(c, "Buildbucket task timed out, task id: %s", taskID)
		}
		logging.Infof(c, "Buildbucket task canceled, task id: %s", taskID)
		return "", 1, nil
	}
	return "", 0, nil
}
