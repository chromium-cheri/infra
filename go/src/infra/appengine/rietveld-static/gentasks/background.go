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

var issuePrivateCache IssuePrivateCacheMap

// CloudTaskPayload represents document in CloudTask (payload)
type CloudTaskPayload struct {
	Path       string
	Private    bool
	EntityKind string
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
	log.Printf("Scanning %s", kind)
	defer log.Printf("Done scanning %s", kind)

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

func scanIssues(ctx context.Context, c chan<- CloudTaskPayload) {
	issue := &Issue{}
	scanner(ctx, "Issue", issue, func(key *datastore.Key) {
		c <- CloudTaskPayload{
			Path:       fmt.Sprintf("/%d", key.IntID()),
			Private:    issue.Private,
			EntityKind: "Issue",
		}
	})
}

func scanPatchSets(ctx context.Context, c chan<- CloudTaskPayload) {
	scanner(ctx, "PatchSet", &struct{}{}, func(key *datastore.Key) {
		pID := key.Parent().IntID()
		c <- CloudTaskPayload{
			Path:       fmt.Sprintf("/%d/patchset/%d", pID, key.IntID()),
			Private:    issuePrivateCache.IsPrivate(ctx, key.Parent()),
			EntityKind: "PatchSet",
		}
	})

}

func scanPatches(ctx context.Context, c chan<- CloudTaskPayload) {
	patch := &Patch{}
	scanner(ctx, "Patch", patch, func(key *datastore.Key) {
		pID := key.Parent().IntID()
		gpKey := key.Parent().Parent()
		gpID := gpKey.IntID()
		private := issuePrivateCache.IsPrivate(ctx, gpKey)
		c <- CloudTaskPayload{
			Path:       fmt.Sprintf("/%d/patchset/%d/%d", gpID, pID, key.IntID()),
			Private:    private,
			EntityKind: "Patch",
		}
		c <- CloudTaskPayload{
			Path:       fmt.Sprintf("/%d/diff/%d/%s", gpID, pID, patch.Filename),
			Private:    private,
			EntityKind: "Patch",
		}
	})
}

// StartBackgroundProcess initializes all variables and prefetches private
// issues. Then, it creates cloudTaskGoRoutines for writing cloud tasks and one
// go routine for each Kind that needs to be imported.
func StartBackgroundProcess(ctx context.Context) {
	// initialize variables
	queuePath = fmt.Sprintf("projects/%s/locations/us-central1/queues/static-gen", os.Getenv("GOOGLE_CLOUD_PROJECT"))
	log.Printf("Queriying Issues for private changes")
	issuePrivateCache = NewIssuePrivateCacheMap(ctx)
	log.Printf("Done querying issues for private changes")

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
	wgS.Add(3)
	go func() {
		scanIssues(ctx, c)
		wgS.Done()
	}()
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
	log.Printf("Waiting for all tasks to be processed")
	wgCT.Wait()
	log.Printf("Done creating cloud tasks")
}
