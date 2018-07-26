// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"encoding/json"
	"fmt"

	"go.chromium.org/luci/buildbucket/proto"
	bbapi "go.chromium.org/luci/common/api/buildbucket/buildbucket/v1"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"golang.org/x/net/context"
	fm "google.golang.org/genproto/protobuf/field_mask"

	admin "infra/tricium/api/admin/v1"
)

const (
	buildbucketBasePath = "/_ah/buildbucket/v1/"
	buildbucketServerURL = "https://chromium-swarm.appspot.com"
)

// BuildbucketServer implements the ServerAPI for the buildbucket service.
// TODO: Refactor this to allow the Buildbucket BuildsClient to be mocked for testing.
var BuildbucketServer buildbucketServer

type buildbucketServer struct {
}

// Trigger implements the TaskServerAPI.
func (s buildbucketServer) Trigger(c context.Context, params *TriggerParameters) (*TriggerResult, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		return nil, errors.Annotate(err, "failed to create oauth client: %v").Err()
	}
	buildbucketService, err := bbapi.New(oauthClient)
	if err != nil {
		return nil, errors.Annotate(err, "failed to create buildbucket client: %v").Err()
	}

	buildbucketService.BasePath = fmt.Sprintf("%s%s", params.ServerURL, buildbucketBasePath)

	// Prepare recipe details.
	recipe, ok := params.Worker.Impl.(*admin.Worker_Recipe)
	if !ok {
		return nil, errors.Annotate(err, "buildbucket client function must be a recipe: %v").Err()
	}

	parameters_json, err := swarmingParametersJSON(params.ServerURL, params.Worker, recipe)
	if err != nil {
		return nil, err
	}

	req := makeRequest(topic(c), params.PubsubUserdata, parameters_json, params.Tags)
	res, err := buildbucketService.Put(req).Context(c).Do()
	if err != nil {
		return nil, errors.Annotate(err, "failed to trigger buildbucket build: %v").Err()
	}

	resJSON, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return nil, errors.Annotate(err, "could not marshal JSON response: %v").Err()
	}
	logging.Infof(c, "scheduled new build: %s", resJSON)
	return &TriggerResult{BuildID: res.Build.Id}, nil
}

// Collect implements the TaskServerAPI.
func (s buildbucketServer) Collect(c context.Context, params *CollectParameters) (*CollectResult, error) {
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		return nil, errors.Annotate(err, "failed to create oauth client: %v").Err()
	}
	buildbucketService := buildbucketpb.NewBuildsPRPCClient(&prpc.Client{
		C:    oauthClient,
		Host: params.ServerURL,
	})

	// Collect result
	build, err := buildbucketService.GetBuild(c, &buildbucketpb.GetBuildRequest{
		Id:     params.BuildID,
		Fields: &fm.FieldMask{Paths: []string{"output.properties.comments", "status"}},
	})
	if err != nil {
		return nil, errors.Annotate(err, "failed to collect results for buildbucket task (id: %d): %v", params.BuildID).Err()
	}

	var result *CollectResult
	switch build.Status {
	case buildbucketpb.Status_SCHEDULED:
	case buildbucketpb.Status_STARTED:
		result.State = Pending
	case buildbucketpb.Status_SUCCESS:
		result.State = Success
	default:
		result.State = Failure
	}
	if build.Output != nil && build.Output.Properties != nil && build.Output.Properties.Fields != nil {
		if val, ok := build.Output.Properties.Fields["comments"]; ok {
			result.BuildbucketOutput = val.GetStringValue()
		}
	}
	return result, nil
}

func swarmingParametersJSON(serverURL string, worker *admin.Worker, recipe *admin.Worker_Recipe) (string, error) {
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
		return "", errors.Annotate(err, "could not marshal recipe into JSON: %v").Err()
	}

	return string(parameters_json), err
}

func makeRequest(pubsubTopic, pubsubUserdata, parameters_json string, tags []string) *bbapi.ApiPutRequestMessage {
	return &bbapi.ApiPutRequestMessage{
		PubsubCallback: &bbapi.ApiPubSubCallbackMessage{
			Topic:    pubsubTopic,
			UserData: pubsubUserdata,
		},
		Tags:           tags,
		ParametersJson: parameters_json,
	}
}
