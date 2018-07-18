// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"encoding/json"
	"fmt"
	"strconv"

	bbproto "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	"go.chromium.org/luci/common/logging"

	// "google.golang.org/genproto/protobuf/field_mask"

	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
)

const (
	buildbucketBasePath      = "/_ah/buildbucket/v1/"
	buildbucketDevServerURL  = "https://chromium-swarm-dev.appspot.com"
	buildbucketProdServerURL = "https://chromium-swarm.appspot.com"
)

// BuildbucketServer implements the TaskServerAPI for the buildbucket service.
var BuildbucketServer buildbucketServer

type buildbucketServer struct {
}

// Trigger implements the TaskServerAPI.
func (s buildbucketServer) Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, tags []string) (*TriggerResult, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client")
		return nil, fmt.Errorf("failed to create oauth client: %v", err)
	}
	buildbucketService, err := buildbucket.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create buildbucket client")
		return nil, fmt.Errorf("failed to create buildbucket client: %v", err)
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
	req := &buildbucket.ApiPutRequestMessage{
		PubsubCallback: &buildbucket.ApiPubSubCallbackMessage{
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

	// Collect result
	// build, err := buildbucketService.GetBuild(c, &bbproto.GetBuildRequest{
	// Id: buildID,
	// Fields: &field_mask.FieldMask{Paths: []string{"output.properties.comments"}}
	// })
	build := bbproto.Build{Id: buildID, Status: bbproto.Status_SUCCESS}

	var result *CollectResult
	if build.Status == bbproto.Status_SCHEDULED || build.Status == bbproto.Status_STARTED {
		result.State = "PENDING"
		return result, nil
	}
	result.State = "COMPLETED"

	if build.Status != bbproto.Status_SUCCESS {
		result.ExitCode = 1
		return result, nil
	}
	result.ExitCode = 0
	// TODO(juliehockett): check all of these for nil
	// result.BuildbucketOutput = build.Output.Properties.Fields["comments"].GetStringValue()
	result.BuildbucketOutput = "{}"
	return result, nil
}
