// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package common implements common functionality for the Tricium service modules.
package common

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/jsonpb"
	isolateservice "github.com/luci/luci-go/common/api/isolate/isolateservice/v1"
	"github.com/luci/luci-go/common/isolated"
	"github.com/luci/luci-go/common/isolatedclient"
	"github.com/luci/luci-go/server/auth"

	"infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
)

const (
	// IsolateDevServerURL specified the URL to the Isolate dev server.
	IsolateDevServerURL = "https://isolateserver-dev.appspot.com"
)

// Isolator defines the interface to the isolate server.
//
// The interface is tuned to the needs of Tricium and Tricium data.
type Isolator interface {
	// IsolateGitFileDetails isolates Git file details based on the corresponding Tricium data type definition.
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

	// IsolateWorker isolates the provided worker.
	//
	// The provided isolated input hash is included in the worker isolate.
	// The command of the worker is used as the command of the worker isolate.
	IsolateWorker(c context.Context, worker *admin.Worker, isolatedInput string) (string, error)

	// LayerIsolates creates isolates files from the provided isolates input and output.
	//
	// The content of the isolates output is copied and the provided isolated input is
	// added as an include.
	LayerIsolates(c context.Context, isolatedInput, isolatedOutput string) (string, error)
}

// IsolateServer represents an Isolateserver server instance.
type IsolateServer struct{}

// IsolateGitFileDetails isolates git file details, see the Isolator interface.
func (*IsolateServer) IsolateGitFileDetails(c context.Context, project, gitRepo, gitRef string, paths []string) (string, error) {
	chunks := make([]*isoChunk, 2)
	mode := 0444

	// Create Git file details chunk.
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
	chunks[0] = &isoChunk{
		data:  []byte(gitDetailsData),
		isIso: false,
	}
	chunks[0].file = &isolated.File{
		Digest: isolated.HashBytes(chunks[0].data),
		Mode:   &mode,
		Size:   &gitDetailsSize,
	}

	// Create isolate chunk.
	iso := isolated.New()
	// TODO(emso): Specify data type file in data type details.
	iso.Files["tricium/data/git_file_details.json"] = *chunks[0].file
	isoData, err := json.Marshal(iso)
	if err != nil {
		return "", fmt.Errorf("failed to marshal git file details isolate: %v", err)
	}
	isoSize := int64(len(isoData))
	chunks[1] = &isoChunk{
		data:  []byte(isoData),
		isIso: true,
	}
	chunks[1].file = &isolated.File{
		Digest: isolated.HashBytes(chunks[1].data),
		Mode:   &mode,
		Size:   &isoSize,
	}

	// Isolate chunks.
	if err := isolateChunks(c, chunks); err != nil {
		return "", fmt.Errorf("failed to isolate chunks: %v", err)
	}

	// Return isolate hash.
	return string(chunks[1].file.Digest), nil
}

// IsolateWorker isolates the command of the provided worker and includes the provided isolated input.
func (*IsolateServer) IsolateWorker(c context.Context, worker *admin.Worker, isolatedInput string) (string, error) {
	mode := 0444
	iso := isolated.New()
	iso.Command = append([]string{worker.Cmd.Exec}, worker.Cmd.Args...)
	iso.Includes = []isolated.HexDigest{isolated.HexDigest(isolatedInput)}
	isoData, err := json.Marshal(iso)
	if err != nil {
		return "", fmt.Errorf("failed to marshal worker isolate: %v", err)
	}
	isoSize := int64(len(isoData))
	chunk := &isoChunk{
		data:  []byte(isoData),
		isIso: true,
	}
	chunk.file = &isolated.File{
		Digest: isolated.HashBytes(chunk.data),
		Mode:   &mode,
		Size:   &isoSize,
	}
	if err := isolateChunks(c, []*isoChunk{chunk}); err != nil {
		return "", fmt.Errorf("failed to isolate chunk: %v", err)
	}
	return string(chunk.file.Digest), nil
}

func (*IsolateServer) LayerIsolates(c context.Context, isolatedInput, isolatedOutput string) (string, error) {
	mode := 0444
	outIso, err := fetchIsolate(c, isolatedOutput)
	if err != nil {
		return "", fmt.Errorf("failed to fetch output isolate: %v", err)
	}
	iso := isolated.New()
	iso.Files = outIso.Files
	iso.Includes = []isolated.HexDigest{isolated.HexDigest(isolatedInput)}
	isoData, err := json.Marshal(iso)
	if err != nil {
		return "", fmt.Errorf("failed to marshal layered isolate: %v", err)
	}
	isoSize := int64(len(isoData))
	chunk := &isoChunk{
		data:  []byte(isoData),
		isIso: true,
	}
	chunk.file = &isolated.File{
		Digest: isolated.HashBytes(chunk.data),
		Mode:   &mode,
		Size:   &isoSize,
	}
	if err := isolateChunks(c, []*isoChunk{chunk}); err != nil {
		return "", fmt.Errorf("failed to isolate chunk for layered isolate: %v", err)
	}
	return string(chunk.file.Digest), nil
}

func isolateChunks(c context.Context, chunks []*isoChunk) error {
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
		return fmt.Errorf("failed to setup auth transport for isolate client: %v", err)
	}
	anonTransport, err := auth.GetRPCTransport(c, auth.NoAuth)
	if err != nil {
		return fmt.Errorf("failed to setup anonymous transport for isolate client: %v", err)
	}
	// TODO(emso): Add check of devserver/dev instance or prod and select isolate server accordingly.
	isoClient := isolatedclient.New(&http.Client{Transport: anonTransport}, &http.Client{Transport: authTransport},
		IsolateDevServerURL, isolatedclient.DefaultNamespace, nil, nil)
	states, err := isoClient.Contains(c, dgsts)
	if err != nil {
		return fmt.Errorf("failed to check isolate contains: %v", err)
	}
	// Push chunks not already present.
	for i, st := range states {
		if st != nil {
			if err := isoClient.Push(c, st, isolatedclient.NewBytesSource(chunks[i].data)); err != nil {
				return fmt.Errorf("failed to push isolate: %v", err)
			}
		}
	}
	return nil
}

func fetchIsolate(c context.Context, digest string) (*isolated.Isolated, error) {
	authTransport, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return nil, fmt.Errorf("failed to setup auth transport for isolate client: %v", err)
	}
	anonTransport, err := auth.GetRPCTransport(c, auth.NoAuth)
	if err != nil {
		return nil, fmt.Errorf("failed to setup anonymous transport for isolate client: %v", err)
	}
	// TODO(emso): Add check of devserver/dev instance or prod and select isolate server accordingly.
	isoClient := isolatedclient.New(&http.Client{Transport: anonTransport}, &http.Client{Transport: authTransport},
		IsolateDevServerURL, isolatedclient.DefaultNamespace, nil, nil)

	// TODO(emso): replace file use with byte buffer, can't write to tmp file on app engine.
	file, err := ioutil.TempFile("", "tricium")
	if err != nil {
		return nil, fmt.Errorf("failed to create tmp file for isolate: %v", err)
	}
	dgst := &isolateservice.HandlersEndpointsV1Digest{Digest: digest}
	if err := isoClient.Fetch(c, dgst, file); err != nil {
		return nil, fmt.Errorf("failed to fetch isolate: %v", err)
	}
	var iso *isolated.Isolated
	var b []byte
	_, err = file.Read(b)
	if err != nil {
		return nil, fmt.Errorf("failed to read tmp file for isolate: %v", err)
	}
	json.Unmarshal(b, iso)
	return iso, nil
}

type isoChunk struct {
	data  []byte
	isIso bool
	file  *isolated.File
}

// MockIsolator mocks the Isolator interface for testing.
type MockIsolator struct{}

// IsolateGitFileDetails is a mock function for MockIsolator.
//
// For any testing actually using the return values, create a new mock.
func (*MockIsolator) IsolateGitFileDetails(c context.Context, project, gitRepo, gitRef string, paths []string) (string, error) {
	return "mockmockmock", nil
}

// IsolateWorker is a mock function for MockIsolator.
//
// For any testing actually using the return values, create a new mock.
func (*MockIsolator) IsolateWorker(c context.Context, worker *admin.Worker, inputIsolate string) (string, error) {
	return "mockmockmock", nil
}

// LAyerIsolates is a mock function for MockIsolator.
//
// For any testing actually using the return values, create a new mock.
func (*MockIsolator) LayerIsolates(c context.Context, isolatedInput, isolatedOutput string) (string, error) {
	return "mockmockmock", nil
}
