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
	"sort"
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

// The timestamp format used by Gerrit. All timestamps are in UTC.
const timeStampLayout = "2006-01-02 15:04:05.000000000"

// GerritPoll represents the last poll of a Gerrit project.
type GerritPoll struct {
	ID            string // datastore key on the form gerrit:instance:project
	Instance      string
	Project       string
	LastTimestamp time.Time
	LastRevisions []string
}

// byUpdateTime sorts changes based on update timestamps.
type byUpdatedTime []gerrit.ChangeInfo

func (c byUpdatedTime) Len() int           { return len(c) }
func (c byUpdatedTime) Swap(i, j int)      { c[i], c[j] = c[j], c[i] }
func (c byUpdatedTime) Less(i, j int) bool { return c[i].Updated.Time().Before(c[i].Updated.Time()) }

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

// pollHandler queries Gerrit for changes since the last poll.
// Each poll to a Gerrit instance and project is logged with a timestamp and
// last seen revisions (within the same second).
// The timestamp of the most recent change in the last poll is used in the next poll,
// (as the value of 'after' in the query string). If no previous poll has been logged,
// then a time corresponding to zero is used (time.Time{}).
// This function will be called periodically by a cron job, but may also be invoked
// directly. That is, it may run concurrently and two parallel runs may query Gerrit
// using the same last poll. This scenario would lead to duplicate tasks in the
// service queue. This is OK because the service queue handler will check for exisiting
// active runs for a change before moving tasks further along the pipeline.
func pollHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// TODO(emso): Get project/instance from luci-config

	// Get time of last seen change for the given instance/project.
	p, err := readLastPoll(ctx, instance, project)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	log.Infof(ctx, "Last poll: %+v", p)

	// Query for changes and account for the fact that results may be truncated
	// and we may need to send several queries to get the full list of changes.
	var changes []gerrit.ChangeInfo
	for {
		c, more, err := queryChanges(ctx, p)
		if err != nil {
			common.ReportServerError(ctx, w, err)
			return
		}
		changes = append(changes, c...)
		// Check if we need to query for more changes, that is, if the
		// results were trunctaed.
		if !more {
			break
		}
		// More changes to get within the scope of this poll, move the poll
		// pointer to the last seen list of changes and then query again.
		p = createPoll(instance, project, c)
	}

	if len(changes) == 0 {
		// No changes found.
		// This accounts for the case where there was no previous poll and no changes.
		log.Infof(ctx, "Poll done. No changes found.")
		return
	}

	// Make sure changes are sorted (most recent change first).
	sort.Sort(sort.Reverse(byUpdatedTime(changes)))

	// Filter out already seen changes, that is, changes seen in the last poll.
	fc := filterOutSeenChanges(changes, p)

	if len(fc) == 0 {
		// No new changes found.
		// This accound for the case where there was a previous poll but no new changes.
		log.Infof(ctx, "Poll done. No new changes found.")
	}

	// Store data for last poll and enqueue service tasks for new changes.
	// These operations should happen in a transaction because by storing the
	// poll data we assume that all new changes have been passed on as service
	// tasks.
	if err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		// Using all seen changes, rather than filtered changes, to store
		// poll data in order to keep the last seen revision. In case there
		// are no changes, then the poll data will be the same.
		if err := storeLastPoll(ctx, instance, project, changes); err != nil {
			return err
		}
		return enqueueChangesAsServiceTasks(ctx, instance, fc)
	}, nil); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Poll done. Found %d new changes.", len(fc))
}

// queryChanges sends one query for changes to Gerrit using the provided poll data. The poll
// data is assumed to correspond to the last seen changes before this query.
// A list of changes is returned in the same order as they were returned by Gerrit.
// The result tuple includes a boolean value to indicate of the result was truncated and
// more queries should be sent to get the full list of changes. For new queries, this function
// should be called again with updated poll data.
func queryChanges(ctx context.Context, p *GerritPoll) ([]gerrit.ChangeInfo, bool, error) {
	var changes []gerrit.ChangeInfo
	// Compose, connect and send.
	url := composeChangesQueryURL(p)
	log.Infof(ctx, "Using URL: %s", url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return changes, false, err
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
		return changes, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return changes, false, err
	}
	// Read and convert response.
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return changes, false, err
	}
	// Remove the magic Gerrit prefix.
	body = bytes.TrimPrefix(body, []byte(")]}'\n"))
	if err = json.Unmarshal(body, &changes); err != nil {
		return changes, false, err
	}
	// Check if changes were truncated.
	more := false
	if len(changes) > 0 && changes[len(changes)-1].MoreChanges {
		more = true
	}
	return changes, more, nil
}

// enqueueChangesAsServiceTasks enqueues one task in the service queue per change.
func enqueueChangesAsServiceTasks(ctx context.Context, instance string, changes []gerrit.ChangeInfo) error {

	// TODO(emso): Only add patchset update events as service tasks.What about change metadata analysis?

	// Enqueue changes as service tasks
	for _, change := range changes {
		// TODO(emso): Add structs for Gerrit data and include in the internal run tracking.
		e := map[string][]string{
			"Name":     {"Gerrit Analysis Request"},
			"Source":   {"Gerrit"},
			"Instance": {instance},
			"Project":  {change.Project},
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

// readLastPoll looks for when a stored timestamp of a last seen change
// for the given project ID. If there is no saved timestamp, a poll object with a
// timestamp corresponding to now and an empty revision is returned.
func readLastPoll(ctx context.Context, instance, project string) (*GerritPoll, error) {
	id := gerritPollID(instance, project)
	key := datastore.NewKey(ctx, "GerritPoll", id, 0, nil)
	e := new(GerritPoll)
	if err := datastore.Get(ctx, key, e); err != nil {
		e.Instance = instance
		e.Project = project
		// If no earlier poll data is found for this project, use now as a
		// timestamp to not get all changes from the beginning of time.
		e.LastTimestamp = time.Now()
		if err == datastore.ErrNoSuchEntity {
			log.Infof(ctx, "Found no previous poll entry for id:%s", id)
			return e, nil
		}
		return e, err
	}
	return e, nil
}

// composeChangesQueryURL composes the URL used to query Gerrit for changes after a given timestamps.
// For cases where there is no previously known timestamp, a timestamp correponding to zero is expected,
// that is, time.Time{}. The zero timestamp corresponds to all previous changes which is the same effect
// as not including 'after' in the query string.
func composeChangesQueryURL(p *GerritPoll) string {
	// TODO(emso): Escape project name as well and consider switching to url.Values.String()
	t := url.QueryEscape(fmt.Sprintf("\"%s\"", p.LastTimestamp.Format(timeStampLayout)))
	return fmt.Sprintf("%s/changes/?q=project:%s+after:%s&o=CURRENT_REVISION", p.Instance, p.Project, t)
}

// filterOutSeenChanges filters out any overlap from this and the previous poll.
// That is, changes are returned as a list sorted by timestamp, with the most recent
// change first. The timestamp of the most recent change in the list is stored for
// each poll and used when querying for the next change. This means the most recent
// change in the first poll will show up last in the next poll.
// The given list of changes is assumed to be sorted and non-empty.
func filterOutSeenChanges(changes []gerrit.ChangeInfo, poll *GerritPoll) []gerrit.ChangeInfo {
	// Check for previous seen changes.
	if len(poll.LastRevisions) == 0 {
		return changes
	}
	// Reverse iteration over past seen changes and current. Count the number of
	// matching past entries and remove those from the current list. Both lists are
	// assumed to be sorted (most recent timestamp first).
	r := 0
	for i, j := len(poll.LastRevisions)-1, len(changes)-1; i >= 0 && j >= 0; i, j = i-1, j-1 {
		if poll.LastRevisions[i] != changes[j].CurrentRevision {
			break
		}
		r++
	}
	return changes[:len(changes)-r]
}

// storeLastPoll stores a GerritPoll entry with the timestamp of the most recent seen change and
// the revisions of all changes seen within the same second. The given list of changes is assumed to
// be sorted (most recent change first) and non-empty.
func storeLastPoll(ctx context.Context, instance, project string, changes []gerrit.ChangeInfo) error {
	e := createPoll(instance, project, changes)
	id := gerritPollID(instance, project)
	log.Infof(ctx, "Storing last seen changes for id:%s, e:%+v", id, e)
	key := datastore.NewKey(ctx, "GerritPoll", id, 0, nil)
	if _, err := datastore.Put(ctx, key, e); err != nil {
		return err
	}
	return nil
}

// createPoll creates a GerritPoll entry based on the given ID, instance, project and
// list of last seen changes.
func createPoll(instance, project string, changes []gerrit.ChangeInfo) *GerritPoll {
	return &GerritPoll{
		ID:            gerritPollID(instance, project),
		Instance:      instance,
		Project:       project,
		LastTimestamp: changes[0].Updated.Time(),
		LastRevisions: extractLastChanges(changes),
	}
}

// extractLastChanges extracts a list of revisions for the most recent changes within the same second.
// The list of changes is assumed to be sorted (most recent change first) and non-empty.
// Timestamps are compared using the formatted timestamp for each change. The formatted timestamp
// corresponds to that used to query Gerrit and it effectively buckets timestamps in seconds.
func extractLastChanges(changes []gerrit.ChangeInfo) []string {
	t := changes[0].Updated.Time()
	var r []string
	for _, change := range changes {
		if timestampsConsideredEqual(change.Updated.Time(), t) {
			r = append(r, change.CurrentRevision)
		} else {
			break
		}
	}
	return r
}

// timestampsConsideredEqual compares two timestamps down to seconds (skipping nanoseconds).
// Both timestamps are assumed to be in UTC, which is the time zone used by Gerrit.
func timestampsConsideredEqual(t1 time.Time, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month() &&
		t1.Day() == t2.Day() && t1.Hour() == t2.Hour() &&
		t1.Minute() == t2.Minute() && t1.Second() == t2.Second()
}

// gerritPollID constructs the ID used to store information about
// the last poll of a Gerrit instance/project.
func gerritPollID(instance, project string) string {
	return fmt.Sprintf("gerrit:%s:%s", instance, project)
}
