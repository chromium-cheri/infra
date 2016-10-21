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
	"strconv"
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

// The timestamp format used by Gerrit (using the reference date). All timestamps are in UTC.
const timeStampLayout = "2006-01-02 15:04:05.000000000"

// GerritProject represents the pollers view of a Gerrit project.
// This includes data about the last poll; timestamp and last seen change ID of the previous poll.
// Timestamp of last successful poll.
// Datastore key used: gerrit:instance:project
type GerritProject struct {
	ID           string
	Instance     string
	Project      string
	LastPoll     time.Time
	LastChangeID string
}

// GerritChange represents the last seen revision for a change in Gerrit.
// Datastore key used: gerrit:instance:project:changeID
type GerritChange struct {
	LastRevision string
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

	// Get last poll data for the given instance/project.
	p, err := readProjectData(ctx, instance, project)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	// If no previous poll, store current time and return.
	if p.LastPoll.IsZero() {
		log.Infof(ctx, "No previous poll for %s/%s. Storing current timestamp and stopping.",
			instance, project)
		p.ID = gerritProjectID(instance, project)
		p.Instance = instance
		p.Project = project
		p.LastPoll = time.Now()
		if err := storeProjectData(ctx, p); err != nil {
			common.ReportServerError(ctx, w, err)
		}
		return
	}
	log.Infof(ctx, "Last poll: %+v", p)

	// Query for changes updated since last poll.
	// Account for the fact that results may be truncated and we may need to send several
	// queries to get the full list of changes.
	var changes []gerrit.ChangeInfo
	// Use this counter to skip already seen changes when more than one page
	// of results is requested.
	s := 0
	for {
		c, more, err := queryChanges(ctx, p, s)
		if err != nil {
			common.ReportServerError(ctx, w, err)
			return
		}
		s += len(c)
		changes = append(changes, c...)
		// Check if we need to query for more changes, that is, if the
		// results were truncated.
		if !more {
			break
		}
	}

	if len(changes) == 0 {
		// No changes found.
		log.Infof(ctx, "Poll done. No changes found.")
		return
	}

	// Make sure changes are sorted (most recent change first).
	sort.Sort(sort.Reverse(byUpdatedTime(changes)))

	// Filter out already seen changes, that is, changes seen in the last poll.
	fc := filterOutSeenChanges(changes, p)

	if len(fc) == 0 {
		// No new changes found.
		// This accounts for the case where there was a previous poll but no new changes.
		log.Infof(ctx, "Poll done. No new changes found.")
		return
	}

	// Store updated project data and enqueue extracted analysis tasks.
	// These operations should happen in a transaction because by storing the
	// project data we assume that all new changes have been enqueued as analysis
	// tasks.
	if err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		// Update tracking of changes, getting back updated changes.
		changes, err := updateTracking(ctx, p, fc)
		if err != nil {
			return err
		}
		// Update tracking of last poll.
		p.LastPoll = fc[0].Updated.Time()
		p.LastChangeID = fc[0].ChangeID
		if err := storeProjectData(ctx, p); err != nil {
			return err
		}
		// Convert to analysis tasks and enqueue.
		tasks := convertToAnalysisTasks(changes)
		return enqueueChangesAsServiceTasks(ctx, tasks)
	}, nil); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Poll done. Found %d new changes.", len(fc))
}

// updateTracking updates the tracking of the given Gerrit project based on the list of
// updated changes. The list is assumed to be non-empty and sorted on update timestamps
// (most recent first). A list of changes where the tracked revision and the current
// revision differ is returned.
func updateTracking(ctx context.Context, p *GerritProject, changes []gerrit.ChangeInfo) ([]gerrit.ChangeInfo, error) {
	var cs []gerrit.ChangeInfo
	pkey := datastore.NewKey(ctx, "GerritProject", p.ID, 0, nil)
	for _, change := range changes {
		// Get tracked change
		id := gerritChangeID(p, change.ChangeID)
		key := datastore.NewKey(ctx, "GerritChange", id, 0, pkey)
		c := new(GerritChange)
		err := datastore.Get(ctx, key, c)
		// If Untracked change:
		if err == datastore.ErrNoSuchEntity {
			log.Infof(ctx, "Found no previous tracked change entry for id:%s", id)
			// Start tracking for draft/new changes and add analysis task.
			if change.Status == "NEW" || change.Status == "DRAFT" {
				c.LastRevision = change.CurrentRevision
				if _, err := datastore.Put(ctx, key, c); err != nil {
					return cs, err
				}
				cs = append(cs, change)
			}
			continue
		}
		if err != nil {
			return cs, err
		}
		// From here on, tracked change.
		// Stop if merged or abandoned. This is where we clean up the project store.
		if change.Status == "MERGED" || change.Status == "ABANDONED" {
			if err := datastore.Delete(ctx, key); err != nil {
				return cs, err
			}
			continue
		}
		// For an unseen revision, update tracking and add analysis task.
		if c.LastRevision != change.CurrentRevision {
			c.LastRevision = change.CurrentRevision
			if _, err := datastore.Put(ctx, key, c); err != nil {
				return cs, err
			}
			cs = append(cs, change)
		}
	}
	return cs, nil
}

// convertToAnalysisTasks converts the given list of changes to analysis tasks to
// be added to the service queue.
func convertToAnalysisTasks(changes []gerrit.ChangeInfo) []*common.AnalysisTask {
	var tasks []*common.AnalysisTask
	for _, c := range changes {
		var fc []common.FileChangeDetails
		files := c.Revisions[c.CurrentRevision].Files
		for k, v := range files {
			fc = append(fc, common.FileChangeDetails{
				Path:   k,
				Status: v.Status,
			})
		}
		tasks = append(tasks, &common.AnalysisTask{
			Context: common.GERRIT,
			GerritChange: common.GerritChangeDetails{
				Instance:        instance,
				Project:         c.Project,
				ChangeID:        c.ChangeID,
				CurrentRevision: c.CurrentRevision,
				FileChanges:     fc,
			},
		})
	}
	return tasks
}

// queryChanges sends one query for changes to Gerrit using the provided poll data and offset.
// The poll data is assumed to correspond to the last seen change before this poll. Within one
// poll, the offset is used to handle consecutive calls to this function.
// A list of changes is returned in the same order as they were returned by Gerrit.
// The result tuple includes a boolean value to indicate of the result was truncated and
// more queries should be sent to get the full list of changes. For new queries within the same
// poll, this function should be called again with an increased offset.
func queryChanges(ctx context.Context, p *GerritProject, offset int) ([]gerrit.ChangeInfo, bool, error) {
	var changes []gerrit.ChangeInfo
	// Compose, connect and send.
	url := composeChangesQueryURL(p, offset)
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
	more := len(changes) > 0 && changes[len(changes)-1].MoreChanges
	return changes, more, nil
}

// enqueueChangesAsServiceTasks enqueues the given analysis tasks.
func enqueueChangesAsServiceTasks(ctx context.Context, tasks []*common.AnalysisTask) error {
	for _, task := range tasks {
		// TODO(emso): Improve this encoding.
		u := url.Values{}
		u.Add("Context", task.Context.String())
		c := &task.GerritChange
		u.Add("Instance", c.Instance)
		u.Add("Project", c.Project)
		u.Add("ChangeID", c.ChangeID)
		u.Add("Revision", c.CurrentRevision)
		for _, file := range c.FileChanges {
			u.Add("File", fmt.Sprintf("%s:%s", file.Path, file.Status))
		}
		t := taskqueue.NewPOSTTask("/queue-handler", u)
		if _, err := taskqueue.Add(ctx, t, "service-queue"); err != nil {
			return err
		}
	}
	return nil
}

// readProjectData reads stored data for a given Gerrit instance and project.
func readProjectData(ctx context.Context, instance, project string) (*GerritProject, error) {
	id := gerritProjectID(instance, project)
	key := datastore.NewKey(ctx, "GerritProject", id, 0, nil)
	e := new(GerritProject)
	err := datastore.Get(ctx, key, e)
	if err == datastore.ErrNoSuchEntity {
		log.Infof(ctx, "Found no previous entry for id:%s", id)
		e.Instance = instance
		e.Project = project
		err = nil
	}
	if err != nil {
		return e, err
	}
	return e, nil
}

// composeChangesQueryURL composes the URL used to query Gerrit for updated
// changes after the timestamps given in the project poll information, together
// with the given result offset (used to handle paging).
func composeChangesQueryURL(p *GerritProject, offset int) string {
	v := url.Values{}
	v.Add("start", strconv.Itoa(offset))
	v.Add("o", "CURRENT_REVISION")
	v.Add("o", "CURRENT_FILES")
	v.Add("q", fmt.Sprintf("project:%s+after:\"%s\"&%s",
		p.Instance, url.QueryEscape(p.Project),
		url.QueryEscape(p.LastPoll.Format(timeStampLayout))))
	return fmt.Sprintf("%s/changes/?%s", p.Instance, v.Encode())
}

// filterOutSeenChanges filters out any overlap from this and the previous poll,
// using the revision last seen in the last poll. The given list of changes is
// assumed to be sorted (most recent update timestamp first) and non-empty.
// The same is true for the returned list.
func filterOutSeenChanges(changes []gerrit.ChangeInfo, poll *GerritProject) []gerrit.ChangeInfo {
	// If no previous seen change, nothing to compare to.
	if poll.LastChangeID == "" {
		return changes
	}
	for i := len(changes) - 1; i >= 0; i-- {
		if changes[i].ChangeID == poll.LastChangeID {
			return changes[:i]
		}
	}
	return changes
}

// storeProjectData stores data for the given Gerrit instance and project.
func storeProjectData(ctx context.Context, p *GerritProject) error {
	log.Infof(ctx, "Storing project data: %+v", p)
	key := datastore.NewKey(ctx, "GerritProject", p.ID, 0, nil)
	_, err := datastore.Put(ctx, key, p)
	return err
}

// gerritProjectID constructs the ID used to store information about
// a Gerrit instance and project.
func gerritProjectID(instance, project string) string {
	return fmt.Sprintf("gerrit:%s:%s", instance, project)
}

// gerritChangeID constructs the ID used to store information about
// a tracked change in Gerrit.
func gerritChangeID(p *GerritProject, changeID string) string {
	return fmt.Sprintf("%s:%s", p.ID, changeID)
}
