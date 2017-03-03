// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package launcher

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	isolateservice "github.com/luci/luci-go/common/api/isolate/isolateservice/v1"
	"github.com/luci/luci-go/common/isolated"
	"github.com/luci/luci-go/common/isolatedclient"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

const (
	isolateServerURL = "https://isolateserver-dev.appspot.com"
)

// LauncherServer represents the Tricium pRPC Launcher server.
type launcherServer struct{}

var server = &launcherServer{}

// Launch processes one launch request to the Tricium Launcher.
func (r *launcherServer) Launch(c context.Context, req *admin.LaunchRequest) (*admin.LaunchResponse, error) {
	logging.Infof(c, "[launcher] Launch request (run ID: %d)", req.RunId)
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if req.Project == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing project")
	}
	if req.GitRepo == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing git repo")
	}
	if req.GitRef == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing git ref")
	}
	if len(req.Paths) == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing paths to analyze")
	}
	if err := launch(c, req, &common.LuciConfigWorkflowProvider{}, &IsolateServer{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to launch workflow: %v", err)
	}
	return &admin.LaunchResponse{}, nil
}

func launch(c context.Context, req *admin.LaunchRequest, wp common.WorkflowProvider, isolator Isolator) error {
	// Guard checking if there is already a stored workflow for the run ID in the request, if so stop here.
	w := &common.Workflow{ID: req.RunId}
	if err := ds.Get(c, w); err != ds.ErrNoSuchEntity {
		logging.Infof(c, "Launch request for launched workflow, run ID: %s", req.RunId)
		return nil
	}
	// Read and convert workflow to string.
	wf, err := wp.ReadConfigForProject(c, req.Project)
	if err != nil {
		return fmt.Errorf("failed to read workflow config for project %s: %v", req.Project, err)
	}
	wfb, err := proto.Marshal(wf)
	if err != nil {
		return fmt.Errorf("failed to marshal workflow proto: %v", err)
	}
	// Prepare workflow config entry to store.
	wfConfig := &common.Workflow{
		ID:                 req.RunId,
		SerializedWorkflow: wfb,
	}
	// Prepare workflow launched request.
	b, err := proto.Marshal(&admin.WorkflowLaunchedRequest{RunId: req.RunId})
	if err != nil {
		return fmt.Errorf("failed to marshal trigger request proto: %v", err)
	}
	wfTask := tq.NewPOSTTask("/tracker/internal/workflow-launched", nil)
	wfTask.Payload = b
	// Isolate initial intput.
	inputHash, err := isolator.IsolateGitFileDetails(c, req.Project, req.GitRepo, req.GitRef, req.Paths)
	if err != nil {
		return fmt.Errorf("failed to isolate git file details: %v", err)
	}
	// Prepare trigger requests for root workers.
	wTasks := []*tq.Task{}
	for _, worker := range wf.RootWorkers() {
		b, err := proto.Marshal(&admin.TriggerRequest{
			RunId:             req.RunId,
			IsolatedInputHash: inputHash,
			Worker:            worker,
		})
		if err != nil {
			return fmt.Errorf("failed to encode driver request: %v", err)
		}
		t := tq.NewPOSTTask("/driver/internal/trigger", nil)
		t.Payload = b
		wTasks = append(wTasks, t)
	}
	return ds.RunInTransaction(c, func(c context.Context) (err error) {
		// Store workflow config.
		if err := ds.Put(c, wfConfig); err != nil {
			return fmt.Errorf("failed to store workflow: %v", err)
		}
		// Running the below two operations in parallel.
		done := make(chan error)
		defer func() {
			if err2 := <-done; err2 != nil {
				err = err2
			}
		}()
		go func() {
			// Mark workflow as launched. Processing of this request needs the stored workflow config.
			if err := tq.Add(c, common.TrackerQueue, wfTask); err != nil {
				done <- fmt.Errorf("failed to enqueue workflow launched track request: %v", err)
			}
			done <- nil
		}()
		// Trigger root workers. Processing of this request needs the stored workflow config.
		if err := tq.Add(c, common.DriverQueue, wTasks...); err != nil {
			return fmt.Errorf("failed to enqueue trigger request(s) for root worker(s): %v", err)
		}
		return nil
	}, nil)
}

type Isolator interface {
	// isolateGitFileDetails isolates Git file details based on the corresponding Tricium data type definition.
	//
	// The Git file details data type should be isolated with the following path tricium/data/git_file_details.json
	// and the following data format:
	// {
	//   platforms: 0 -- for ANY platform
	//   repository: gitRepo
	//   ref: gitRef
	//   path: paths[0]
	//   path: paths[1]
	//   ...
	// }
	// Note that this isolate has not command and includes no other isolates.
	IsolateGitFileDetails(c context.Context, project, gitRepo, gitRef string, paths []string) (string, error)
}

type IsolateServer struct{}

// IsolateGitFileDetails isolates git file details, see the Isolator interface.
func (*IsolateServer) IsolateGitFileDetails(c context.Context, project, gitRepo, gitRef string, paths []string) (string, error) {
	chunks := make([]*isoChunk, 2)
	mode := 0444

	// Create Git file details data.
	gitDetailsData, err := (&jsonpb.Marshaler{}).MarshalToString(&tricium.Data_GitFileDetails{
		Platforms:  0,
		Repository: gitRepo,
		Ref:        gitRef,
		Path:       paths,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal git file details to JSON: %v", err)
	}
	gitDetailsSize := int64(len(gitDetailsData))
	chunks[0].data = []byte(gitDetailsData)
	chunks[0].isIso = false
	chunks[0].file = &isolated.File{
		Digest: isolated.HashBytes(chunks[0].data),
		Mode:   &mode,
		Size:   &gitDetailsSize,
	}

	// Create isolate.
	iso := isolated.New()
	iso.Files["tricium/data/git_file_details.json"] = *chunks[0].file
	isoData, err := json.Marshal(iso)
	if err != nil {
		return "", fmt.Errorf("failed to marshal git file details isolate: %v", err)
	}
	isoSize := int64(len(isoData))
	chunks[1].data = []byte(isoData)
	chunks[1].isIso = true
	chunks[1].file = &isolated.File{
		Digest: isolated.HashBytes(chunks[1].data),
		Mode:   &mode,
		Size:   &isoSize,
	}

	// Check presence of isolated files.
	dgsts := make([]*isolateservice.HandlersEndpointsV1Digest, len(chunks))
	for i, chnk := range chunks {
		dgsts[i] = &isolateservice.HandlersEndpointsV1Digest{
			Digest:     string(chnk.file.Digest),
			Size:       *chnk.file.Size,
			IsIsolated: chnk.isIso,
		}
	}
	authTransport, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return "", fmt.Errorf("failed to setup auth transport for isolate client: %v", err)
	}
	anonTransport, err := auth.GetRPCTransport(c, auth.NoAuth)
	if err != nil {
		return "", fmt.Errorf("failed to setup anonymous transport for isolate client: %v", err)
	}
	isoClient := isolatedclient.New(&http.Client{Transport: anonTransport}, &http.Client{Transport: authTransport},
		isolateServerURL, isolatedclient.DefaultNamespace, nil, nil)
	states, err := isoClient.Contains(c, dgsts)
	if err != nil {
		return "", fmt.Errorf("failed to check isolate contains: %v", err)
	}

	// Push isolates not already present.
	for i, st := range states {
		if st != nil {
			if err := isoClient.Push(c, st, isolatedclient.NewBytesSource(chunks[i].data)); err != nil {
				return "", fmt.Errorf("failed to push isolate: %v", err)
			}
		}
	}

	// Return isolate hash.
	return string(chunks[1].file.Digest), nil
}

type isoChunk struct {
	data  []byte
	isIso bool
	file  *isolated.File
}
