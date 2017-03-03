// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"encoding/base64"
	"fmt"
	"net/http"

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
	isolateServerURL  = "https://isolateserver-dev.appspot.com"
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
	if err := trigger(c, req, &common.DatastoreWorkflowConfigProvider{}, &swarmingEndpointAPI{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to trigger worker: %v", err)
	}
	return &admin.TriggerResponse{}, nil
}

func trigger(c context.Context, req *admin.TriggerRequest, wp common.WorkflowProvider, sw swarmingAPI) error {
	_, err := wp.ReadConfigForRun(c, req.RunId)
	if err != nil {
		return fmt.Errorf("failed to read workflow config: %v", err)
	}
	// TODO(emso): Auth check.
	// TODO(emso): Runtime type check.
	// TODO(emso): Isolate swarming input.
	isolate := "f62bbf35b334cde8f8c05add95e0cf2c74c0688a"

	// TODO(emso): Launch swarming task and get actual task ID.
	// runID, worker name, and hash to isolated input in pubsub userdata.
	taskID, err := sw.trigger(c, req, isolate)
	if err != nil {
		return fmt.Errorf("failed to call trigger on swarming API: %v", err)
	}
	// Mark worker as launched.
	b, err := proto.Marshal(&admin.WorkerLaunchedRequest{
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
	trigger(c context.Context, req *admin.TriggerRequest, isolate string) (string, error)
}

type swarmingEndpointAPI struct {
}

func (*swarmingEndpointAPI) trigger(c context.Context, req *admin.TriggerRequest, isolate string) (string, error) {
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
	// Marshal trigger request to put in PubSub user data.
	b, err := proto.Marshal(req)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to marshal trigger request for PubSub user data: %v", err)
		return "", fmt.Errorf("failed to marshal PubSub user data for swarming task: %v", err)
	}
	userdata := base64.StdEncoding.EncodeToString(b)
	logging.Infof(c, "[driver] Triggering swarming task, PubSub userdata: %q", userdata)
	res, err := swarmingService.Tasks.New(&swarming.SwarmingRpcsNewTaskRequest{
		Name:           "tricium-hello",
		Priority:       100,
		ExpirationSecs: 21600,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Dimensions: []*swarming.SwarmingRpcsStringPair{
				{
					Key:   "pool",
					Value: "default",
				},
				{
					Key:   "os",
					Value: "Ubuntu",
				},
			},
			ExecutionTimeoutSecs: 3600,
			InputsRef: &swarming.SwarmingRpcsFilesRef{
				Isolated:       isolate,
				Isolatedserver: isolateServerURL,
				Namespace:      isolatedclient.DefaultNamespace,
			},
			IoTimeoutSecs: 1200,
		},
		PubsubTopic:    "projects/tricium-dev/topics/worker-completion",
		PubsubUserdata: userdata,
	}).Do()
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to trigger swarming task: %v", err)
		return "", fmt.Errorf("failed to trigger swarming task: %v", err)
	}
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
