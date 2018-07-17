// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/isolatedclient"
	"go.chromium.org/luci/common/logging"

	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
)

const (
	swarmingBasePath      = "/_ah/api/swarming/v1/"
	swarmingDevServerURL  = "https://chromium-swarm-dev.appspot.com"
	swarmingProdServerURL = "https://chromium-swarm.appspot.com"
)

// SwarmingServer implements the ServerAPI for the swarming service.
var SwarmingServer swarmingServer

type swarmingServer struct {
}

// Trigger implements the ServerAPI.
func (s swarmingServer) Trigger(c context.Context, serverURL, isolateServerURL string, worker *admin.Worker, workerIsolate, pubsubUserdata string, runId int64) (string, error) {
	tags := swarmingTags(c, worker.Name, runId)
	pubsubTopic := common.Topic(c)
	// Prepare task dimensions.
	dims := []*swarming.SwarmingRpcsStringPair{}
	for _, d := range worker.Dimensions {
		// Extracting dimension key and value.
		// Note that ':' may appear in the value but not the key.
		dim := strings.SplitN(d, ":", 2)
		if len(dim) != 2 {
			return "", fmt.Errorf("failed to split dimension: %q", d)
		}
		dims = append(dims, &swarming.SwarmingRpcsStringPair{Key: dim[0], Value: dim[1]})
	}
	// Prepare CIPD input packages.
	cipd := &swarming.SwarmingRpcsCipdInput{}
	for _, p := range worker.CipdPackages {
		cipd.Packages = append(cipd.Packages, &swarming.SwarmingRpcsCipdPackage{
			PackageName: p.PackageName,
			Path:        p.Path,
			Version:     p.Version,
		})
	}
	// Need to increase the timeout to get a response from the Swarming service.
	c, _ = context.WithTimeout(c, 60*time.Second)
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client")
		return "", fmt.Errorf("failed to create oauth client: %v", err)
	}
	swarmingService, err := swarming.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create swarming client")
		return "", fmt.Errorf("failed to create swarming client: %v", err)
	}
	// TODO(emso): Read timeouts from the analyzer config.
	// Prepare properties.
	props := &swarming.SwarmingRpcsTaskProperties{
		Dimensions:           dims,
		ExecutionTimeoutSecs: 600,
		IoTimeoutSecs:        600,
		InputsRef: &swarming.SwarmingRpcsFilesRef{
			Isolated:       workerIsolate,
			Isolatedserver: isolateServerURL,
			Namespace:      isolatedclient.DefaultNamespace,
		},
	}
	// Only include CIPD input if there are packages.
	if len(cipd.Packages) > 0 {
		props.CipdInput = cipd
	}
	swarmingService.BasePath = fmt.Sprintf("%s%s", serverURL, swarmingBasePath)
	res, err := swarmingService.Tasks.New(&swarming.SwarmingRpcsNewTaskRequest{
		Name:           "tricium:" + worker.Name,
		Priority:       100,
		ExpirationSecs: 21600,
		Properties:     props,
		PubsubTopic:    pubsubTopic,
		PubsubUserdata: pubsubUserdata,
		Tags:           tags,
	}).Do()
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to trigger swarming task")
		return "", fmt.Errorf("failed to trigger swarming task: %v", err)
	}
	logging.Infof(c, "Worker triggered, ID: %q, name: %q, dimensions: %v, pubsub topic: %q, input isolate: %q",
		res.TaskId, worker.Name, dims, pubsubTopic, workerIsolate)
	return res.TaskId, nil
}

// Collect implements the ServerAPI.
func (s swarmingServer) Collect(c context.Context, serverURL, taskID string) (string, int64, error) {
	// Need to increase the timeout to get a response from the Swarming service.
	c, _ = context.WithTimeout(c, 60*time.Second)
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create oauth client: %v", err)
	}
	swarmingService, err := swarming.New(oauthClient)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create swarming client: %v", err)
	}
	swarmingService.BasePath = fmt.Sprintf("%s%s", serverURL, swarmingBasePath)
	res, err := swarmingService.Task.Result(taskID).Do()
	if err != nil {
		return "", 0, fmt.Errorf("failed to collect results for swarming task (id: %s): %v", taskID, err)
	}
	if res.ExitCode != 0 {
		logging.Infof(c, "Swarming task failed, exit code: %d, task id: %s", res.ExitCode, taskID)
		return "", res.ExitCode, nil
	}
	if res.OutputsRef == nil {
		return "", 0, fmt.Errorf("missing isolated output, task id: %s", taskID)
	}
	return res.OutputsRef.Isolated, res.ExitCode, nil
}
