// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the gerrit-poller module.
package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/build/gerrit"
	"golang.org/x/net/context"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"
	"google.golang.org/appengine/urlfetch"

	"infra/tricium/service/common"
)

const (
	instance = "https://chromium-review.googlesource.com"
	scope    = "https://www.googleapis.com/auth/gerritcodereview"
	project  = "playground/gerrit-tricium"
)

const timeStampLayout = "2006-01-02 15:04:05.000000000"

// GerritPoll represents the last poll of a Gerrit project.
type GerritPoll struct {
	ID            string // datastore key on the form gerrit:instance:project
	Instance      string
	Project       string
	LastTimestamp string
	LastRevision  string
}

func init() {
	http.HandleFunc("/gerrit-poller/status", statusPageHandler)
	http.HandleFunc("/gerrit-poller/poll", pollHandler)
}

func statusPageHandler(w http.ResponseWriter, r *http.Request) {
	// TODO(emso): Add Gerrit poller stats
	d := map[string]interface{}{
		"Msg": "Status of the Gerrit Poller ...",
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
}

func pollHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// TODO(emso): Get project/instance from luci-config

	// Query Gerrit for changes
	changes, err := queryChanges(ctx, instance, project)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	if err := enqueueChangesAsServiceTasks(ctx, changes); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	d := map[string]interface{}{
		"Msg": fmt.Sprintf("Poll done.\nChangeInfo: %+v\n", changes),
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
}

// enqueueChangesAsServiceTasks enqueues one task in the service queue per change.
func enqueueChangesAsServiceTasks(ctx context.Context, changes []gerrit.ChangeInfo) error {
	// Enqueue changes as service tasks
	for _, change := range changes {
		e := map[string][]string{
			"Name":     {"Gerrit Analysis Request"},
			"Source":   {"Gerrit"},
			"ChangeId": {change.ChangeID},
			"Revision": {change.CurrentRevision},
		}
		t := taskqueue.NewPOSTTask("/queue-handler", e)
		if _, err := taskqueue.Add(ctx, t, "service-queue"); err != nil {
			return err
		}
	}
	return nil
}

// queryChanges queries Gerrit for changes for the given Gerrit instance and project.
func queryChanges(ctx context.Context, instance string, project string) ([]gerrit.ChangeInfo, error) {
	// Get time of last seen change for the given instance/project.
	p, err := lastPoll(ctx, instance, project)
	if err != nil {
		return nil, err
	}
	log.Infof(ctx, "Last poll: %+v", p)

	// Compose, connect and send.
	url := changesQueryURL(instance, project, p)
	log.Infof(ctx, "Using URL: %s", url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	c := &http.Client{
		Transport: &oauth2.Transport{
			Source: google.AppEngineTokenSource(ctx, scope),
			Base:   &urlfetch.Transport{Context: ctx},
		},
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read and convert response.
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// Remove the magic Gerrit prefix, see the "Output Format" section in
	// https://dev.vaadin.com/review/Documentation/rest-api.html.
	if bytes.HasPrefix(body, []byte(")]}'\n")) {
		index := bytes.IndexByte(body, '\n')
		if index > -1 {
			body = body[(index + 1):]
		}
	}
	var changes []gerrit.ChangeInfo
	if err = json.Unmarshal(body, &changes); err != nil {
		return nil, err
	}

	// Filter out already seen changes
	log.Infof(ctx, "Number changes before filtering: %d", len(changes))
	changes = filterOutSeenChanges(changes, p)
	log.Infof(ctx, "Number changes after filtering: %d", len(changes))

	// Store time of last seen change.
	if err := storeTimeOfLastSeenChange(ctx, instance, project, changes); err != nil {
		return nil, err
	}

	return changes, nil
}

// filterOutSeenChanges filters out any overlap from this and the previous poll.
// That is, changes are returned as a list sorted by timestamp, with the most recent
// change first. The timestamp of the most recent change in the list is stored for
// each poll and used when querying for the next change. This means the most recent
// change in the first poll will show up last in the next poll.
func filterOutSeenChanges(changes []gerrit.ChangeInfo, poll *GerritPoll) []gerrit.ChangeInfo {
	if poll.LastRevision == "" {
		return changes
	}
	// Oldest change is last in the list of changes
	// https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#list-changes
	c := changes[len(changes)-1]
	if c.CurrentRevision == poll.LastRevision {
		return changes[0 : len(changes)-1]
	}
	return changes
}

// timeOfLastSeenChange looks for when a stored timestamp of a last seen change
// for the given instance and project. If there is no saved timestamp, nil is returned.
func lastPoll(ctx context.Context, instance string, project string) (*GerritPoll, error) {
	id := gerritPollKey(instance, project)
	key := datastore.NewKey(ctx, "GerritPoll", id, 0, nil)
	e := new(GerritPoll)
	if err := datastore.Get(ctx, key, e); err != nil {
		e.LastTimestamp = time.Time{}.Format(timeStampLayout)
		e.LastRevision = ""
		if err == datastore.ErrNoSuchEntity {
			log.Infof(ctx, "Found no previous poll entry for id:%s", id)
			return e, nil
		}
		return e, err
	}

	log.Infof(ctx, "Found previous poll entry for id:%s, e: %+v", id, e)
	return e, nil
}

func changesQueryURL(instance string, project string, poll *GerritPoll) string {
	t := url.QueryEscape(fmt.Sprintf("\"%s\"", poll.LastTimestamp))
	return fmt.Sprintf("%s/changes/?q=project:%s+after:%s&o=CURRENT_REVISION", instance, project, t)
}

func storeTimeOfLastSeenChange(ctx context.Context, instance string, project string, changes []gerrit.ChangeInfo) error {
	id := gerritPollKey(instance, project)
	if len(changes) == 0 {
		log.Infof(ctx, "No timestamp to store for id:%s", id)
		return nil
	}
	key := datastore.NewKey(ctx, "GerritPoll", id, 0, nil)
	// Most recent change is first in the list of changes
	// https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#list-changes
	e := &GerritPoll{
		ID:            id,
		Instance:      instance,
		Project:       project,
		LastTimestamp: changes[0].Updated.Time().Format(timeStampLayout),
		LastRevision:  changes[0].CurrentRevision,
	}
	log.Infof(ctx, "Storing last seen change for id:%s, e:%+v, e: ", id, e, e)
	if _, err := datastore.Put(ctx, key, e); err != nil {
		return err
	}
	return nil
}

func gerritPollKey(instance string, project string) string {
	return fmt.Sprintf("gerrit:%s:%s", instance, project)
}
