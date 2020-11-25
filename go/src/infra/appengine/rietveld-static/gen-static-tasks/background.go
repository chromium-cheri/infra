// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	cloudtask "cloud.google.com/go/cloudtasks/apiv2"
	"google.golang.org/appengine/datastore"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"
)

const (
	cloudTaskGoRoutines int = 50
	saveCursorAfter     int = 10000
)

var cloudTaskClient *cloudtask.Client
var queuePath string

var issuePrivateCache *issuePrivateCacheMap = &issuePrivateCacheMap{}

// CloudTaskPayload represents document in CloudTask (payload)
type CloudTaskPayload struct {
	Path    string
	Private bool
}

// processCloudTaskQueue drains channel and creates Cloud Task.
func processCloudTaskQueue(ctx context.Context, c <-chan CloudTaskPayload) {
	for cloudTaskPayload := range c {
		payload, err := json.Marshal(cloudTaskPayload)
		if err != nil {
			panic(err)
		}

		req := &taskspb.CreateTaskRequest{
			Parent: queuePath,
			Task: &taskspb.Task{
				// https://godoc.org/google.golang.org/genproto/googleapis/cloud/tasks/v2#AppEngineHttpRequest
				MessageType: &taskspb.Task_AppEngineHttpRequest{
					AppEngineHttpRequest: &taskspb.AppEngineHttpRequest{
						HttpMethod:  taskspb.HttpMethod_POST,
						RelativeUri: "/static-gen-task-handler",
						Body:        payload,
					},
				},
			},
		}

		_, err = cloudTaskClient.CreateTask(ctx, req)
		if err != nil {
			panic(err)
		}
	}
}

// scanner queries entire datastore Kind and mutates `doc` with results.
func scanner(ctx context.Context, kind string, doc interface{}, cb func(key *datastore.Key)) {
	cs := NewCursorSaver(ctx, kind)
	cursor := cs.RestoreCursor(ctx)
	q := datastore.NewQuery(kind)
	if cursor != nil {
		q.Start(*cursor)
	}
	t := q.Run(ctx)
	for i := 0; ; i++ {
		key, err := t.Next(doc)
		if err == datastore.Done {
			break
		}
		if err != nil {
			panic(err.Error())
		}
		cb(key)
		if i == saveCursorAfter {
			c, err := t.Cursor()
			if err == nil {
				cs.UpdateCursor(ctx, &c)
			}
		}
	}
}

// Issue contains partial document structure in Datastore for kind Issue
type Issue struct {
	Private bool `datastore:"private"`
}

func scanIssues(ctx context.Context, c chan<- CloudTaskPayload) {
	issue := &Issue{}
	scanner(ctx, "Issue", issue, func(key *datastore.Key) {
		issuePrivateCache.Store(key, issue.Private)
		c <- CloudTaskPayload{
			Path:    fmt.Sprintf("/%d", key.IntID()),
			Private: issue.Private,
		}
	})
}

func scanPatchSets(ctx context.Context, c chan<- CloudTaskPayload) {
	scanner(ctx, "PatchSet", &struct{}{}, func(key *datastore.Key) {
		pID := key.Parent().IntID()
		c <- CloudTaskPayload{
			Path:    fmt.Sprintf("/%d/patchset/%d", pID, key.IntID()),
			Private: issuePrivateCache.Get(ctx, key.Parent()),
		}
	})

}

// Patch contains partial document structure in Datastore for kind Patch
type Patch struct {
	Filename string `datastore:"filename"`
}

func scanPatches(ctx context.Context, c chan<- CloudTaskPayload) {
	patch := &Patch{}
	scanner(ctx, "Patch", patch, func(key *datastore.Key) {
		pID := key.Parent().IntID()
		gpKey := key.Parent().Parent()
		gpID := gpKey.IntID()
		private := issuePrivateCache.Get(ctx, gpKey)
		c <- CloudTaskPayload{
			Path:    fmt.Sprintf("/%d/patchset/%d/%d", gpID, pID, key.IntID()),
			Private: private,
		}
		c <- CloudTaskPayload{
			Path:    fmt.Sprintf("/%d/diff/%d/%s", gpID, pID, patch.Filename),
			Private: private,
		}
	})
}

func backgroundProcessing(ctx context.Context) {
	queuePath = fmt.Sprintf("projects/%s/locations/us-central1/queues/static-gen", os.Getenv("GOOGLE_CLOUD_PROJECT"))

	// Logic to create cloud tasks
	c := make(chan CloudTaskPayload)
	wgCT := &sync.WaitGroup{}
	wgCT.Add(cloudTaskGoRoutines)
	for i := 0; i < cloudTaskGoRoutines; i++ {
		go func() {
			processCloudTaskQueue(ctx, c)
			wgCT.Done()
		}()
	}

	// Logic to scan datastore entries
	wgS := &sync.WaitGroup{}
	// First import issues, to populate cache
	scanIssues(ctx, c)

	// Populate PatchSets and Patches in parallel
	wgS.Add(2)
	go func() {
		scanPatchSets(ctx, c)
		wgS.Done()
	}()
	go func() {
		scanPatches(ctx, c)
		wgS.Done()
	}()

	wgS.Wait()
	close(c)
	wgCT.Wait()
	log.Printf("Done creating cloud tasks")
}
