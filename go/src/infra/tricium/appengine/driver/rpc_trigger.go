// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang/protobuf/proto"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/api/swarming/swarming/v1"
	"github.com/luci/luci-go/common/isolatedclient"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
)

// DriverServer represents the Tricium pRPC Driver server.
type driverServer struct{}

var server = &driverServer{}

const (
	swarmingBasePath  = "https://chromium-swarm-dev.appspot.com/_ah/api/swarming/v1/"
	swarmingServerURL = "https://chromium-swarm-dev.appspot.com"
)

// Trigger triggers processes one trigger request to the Tricium driver.
func (*driverServer) Trigger(c context.Context, req *admin.TriggerRequest) (*admin.TriggerResponse, error) {
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if req.Worker == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing worker name")
	}
	if req.IsolatedInputHash == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing isolated input hash")
	}
	if err := trigger(c, req, &common.DatastoreWorkflowConfigProvider{}, &swarmingEndpointAPI{}, &common.IsolateServer{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to trigger worker: %v", err)
	}
	return &admin.TriggerResponse{}, nil
}

func trigger(c context.Context, req *admin.TriggerRequest, wp common.WorkflowProvider, sw swarmingAPI, isolator common.Isolator) error {
	workflow, err := wp.ReadConfigForRun(c, req.RunId)
	if err != nil {
		return fmt.Errorf("failed to read workflow config: %v", err)
	}
	worker, err := workflow.GetWorker(req.Worker)
	if err != nil {
		return fmt.Errorf("unknown worker in workflow, worker: %s", worker.Name)
	}
	// TODO(emso): Auth check.
	// TODO(emso): Runtime type check.
	workerIsolate, err := isolator.IsolateWorker(c, worker, req.IsolatedInputHash)
	if err != nil {
		return fmt.Errorf("failed to isolate command for trigger: %v", err)
	}
	logging.Infof(c, "[driver] Created worker isolate, hash: %q", workerIsolate)
	// Create PubSub userdata for trigger request.
	b, err := proto.Marshal(req)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to marshal trigger request for PubSub user data: %v", err)
		return fmt.Errorf("failed to marshal PubSub user data for swarming task: %v", err)
	}
	userdata := base64.StdEncoding.EncodeToString(b)
	logging.Infof(c, "[driver] PubSub userdata for trigger: %q", userdata)
	// Trigger worker.
	taskID, err := sw.trigger(c, worker, workerIsolate, userdata, workflow.WorkerTopic)
	if err != nil {
		return fmt.Errorf("failed to call trigger on swarming API: %v", err)
	}
	// Mark worker as launched.
	b, err = proto.Marshal(&admin.WorkerLaunchedRequest{
		RunId:             req.RunId,
		Worker:            req.Worker,
		IsolatedInputHash: req.IsolatedInputHash,
		SwarmingUrl:       swarmingServerURL,
		TaskId:            taskID,
	})
	if err != nil {
		return fmt.Errorf("failed to encode worker launched request: %v", err)
	}
	t := tq.NewPOSTTask("/tracker/internal/worker-launched", nil)
	t.Payload = b
	return tq.Add(c, common.TrackerQueue, t)
}

type swarmingAPI interface {
	trigger(c context.Context, worker *admin.Worker, workerIsolate, pubsubUserdata, pubsubTopic string) (string, error)
}

type swarmingEndpointAPI struct {
}

func (*swarmingEndpointAPI) trigger(c context.Context, worker *admin.Worker, workerIsolate, pubsubUserdata, pubsubTopic string) (string, error) {
	dims := []*swarming.SwarmingRpcsStringPair{}
	for _, d := range worker.Dimensions {
		dim := strings.Split(d, ":")
		if len(dim) != 2 {
			return "", fmt.Errorf("failed to split dimension: %q", d)
		}
		dims = append(dims, &swarming.SwarmingRpcsStringPair{Key: dim[0], Value: dim[1]})
	}
	oauthClient, err := getOAuthClient(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create oauth client: %v", err)
		return "", fmt.Errorf("failed to create oauth client: %v", err)
	}
	swarmingService, err := swarming.New(oauthClient)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to create swarming client: %v", err)
		return "", fmt.Errorf("failed to create swarming client: %v", err)
	}
	swarmingService.BasePath = swarmingBasePath
	res, err := swarmingService.Tasks.New(&swarming.SwarmingRpcsNewTaskRequest{
		Name:           worker.Name,
		Priority:       100,
		ExpirationSecs: 21600,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Dimensions:           dims,
			ExecutionTimeoutSecs: 3600,
			InputsRef: &swarming.SwarmingRpcsFilesRef{
				Isolated:       workerIsolate,
				Isolatedserver: common.IsolateDevServerURL,
				Namespace:      isolatedclient.DefaultNamespace,
			},
			IoTimeoutSecs: 1200,
		},
		PubsubTopic:    pubsubTopic,
		PubsubUserdata: pubsubUserdata,
	}).Do()
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to trigger swarming task: %v", err)
		return "", fmt.Errorf("failed to trigger swarming task: %v", err)
	}
	logging.Infof(c, "[driver] Worker triggered, ID: %q, name: %q, dimensions: %v, pubsub topic: %s", res.TaskId, worker.Name, dims, pubsubTopic)
	return res.TaskId, nil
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
