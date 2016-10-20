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
// Timestamp is either the time when the last poll ran, used for new project before the first change
// has been seen, or the timestamp of the last seen update.
// Changes (with status NEW/DRAFT) are tracked to determine how a change was updated.
type GerritProject struct {
	ID             string // datastore key on the form gerrit:instance:project
	Instance       string
	Project        string
	LastPoll       time.Time
	LastChangeID   string
	TrackedChanges map[string]string // ChangeID mapped to CurrentRevision
}

// Load loads a GerritProject entry from datastore, converting fields
// with unknown names into entries in the tracked changes map.
// This is part of the datastore.PropertyLoadSaver interface.
func (g *GerritProject) Load(ps []datastore.Property) error {
	g.TrackedChanges = make(map[string]string)
	for _, p := range ps {
		if p.Name == "ID" {
			g.ID = p.Value.(string)
		} else if p.Name == "Instance" {
			g.Instance = p.Value.(string)
		} else if p.Name == "Project" {
			g.Project = p.Value.(string)
		} else if p.Name == "LastPoll" {
			g.LastPoll = p.Value.(time.Time)
		} else if p.Name == "LastChangeID" {
			g.LastChangeID = p.Value.(string)
		} else {
			g.TrackedChanges[p.Name] = p.Value.(string)
		}
	}
	return nil
}

// Save converts a GerritProject entry to a slice of datastore properties,
// converting tracked changes into a datastore properties with keys converted
// to property names.
// This is part of the datastore.PropertyLoadSaver interface.
func (g *GerritProject) Save() ([]datastore.Property, error) {
	// Convert named fields to properties.
	ps := []datastore.Property{
		{Name: "ID", Value: g.ID},
		{Name: "Instance", Value: g.Instance},
		{Name: "Project", Value: g.Project},
		{Name: "LastPoll", Value: g.LastPoll},
		{Name: "LastChangeID", Value: g.LastChangeID},
	}
	// Fill up the rest of the slice with map entries.
	for k, v := range g.TrackedChanges {
		ps = append(ps, datastore.Property{
			Name:  k,
			Value: v,
		})
	}
	return ps, nil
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
	if p.LastPoll.Equal(time.Time{}) {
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
		// results were trunctaed.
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

	// Compare new changes to tracked changes, create new analysis tasks, and update the
	// tracking to correspond to the new changes.
	tasks, err := updateTrackingAndExtractTasks(p, fc)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	// Store updated project data and enqueue extracted analysis tasks.
	// These operations should happen in a transaction because by storing the
	// project data we assume that all new changes have been enqueued as analysis
	// tasks.
	if err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		// Using all seen changes, rather than filtered changes, to store
		// poll data in order to keep the last seen revision. In case there
		// are no changes, then the poll data will be the same.
		if err := storeProjectData(ctx, p); err != nil {
			return err
		}
		return enqueueChangesAsServiceTasks(ctx, tasks)
	}, nil); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Poll done. Found %d new changes.", len(fc))
}

// updateTrackingAndExtractTasks updates the tracking of the given gerrit project based on the list of
// updated changes. The list is assumed to be sorted on update timestamps (most recent first).
// Tracked change data is compared to new change data, and changes to the current revision results in the
// creation of an analysis task.
func updateTrackingAndExtractTasks(p *GerritProject, changes []gerrit.ChangeInfo) ([]common.AnalysisTask, error) {
	var a []common.AnalysisTask
	for _, c := range changes {
		rev, ok := p.TrackedChanges[c.ChangeID]
		// For tracked changes
		if ok {
			// Stop if merged or abandoned. This is where we clean up the project store.
			if c.Status == "MERGED" || c.Status == "ABANDONED" {
				delete(p.TrackedChanges, c.ChangeID)
				continue
			}
			// For an unseen revision, update tracking and add analysis task.
			if rev != c.CurrentRevision {
				p.TrackedChanges[c.ChangeID] = c.CurrentRevision
				a = append(a, createAnalysisTask(p.Instance, c))
			}
		} else {
			// For untracked changes
			// Start tracking for draft/new changes and add analysis task.
			if c.Status == "NEW" || c.Status == "DRAFT" {
				p.TrackedChanges[c.ChangeID] = c.CurrentRevision
				a = append(a, createAnalysisTask(p.Instance, c))
			}
		}
	}
	// Update tracking of last poll
	p.LastPoll = changes[0].Updated.Time()
	p.LastChangeID = changes[0].ChangeID
	return a, nil
}

// createAnalysisTask creates an analysis task from the given Gerrit change.
func createAnalysisTask(instance string, c gerrit.ChangeInfo) common.AnalysisTask {
	var fc []common.FileChangeDetails
	files := c.Revisions[c.CurrentRevision].Files
	for k, v := range files {
		fc = append(fc, common.FileChangeDetails{
			Path:   k,
			Status: v.Status,
		})
	}
	return common.AnalysisTask{
		Context: common.GERRIT,
		GerritChange: common.GerritChangeDetails{
			Instance:        instance,
			Project:         c.Project,
			ChangeID:        c.ChangeID,
			CurrentRevision: c.CurrentRevision,
			FileChanges:     fc,
		},
	}
}

// queryChanges sends one query for changes to Gerrit using the provided poll data. The poll
// data is assumed to correspond to the last seen changes before this query.
// A list of changes is returned in the same order as they were returned by Gerrit.
// The result tuple includes a boolean value to indicate of the result was truncated and
// more queries should be sent to get the full list of changes. For new queries, this function
// should be called again with updated poll data.
func queryChanges(ctx context.Context, p *GerritProject, s int) ([]gerrit.ChangeInfo, bool, error) {
	var changes []gerrit.ChangeInfo
	// Compose, connect and send.
	url := composeChangesQueryURL(p, s)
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

// enqueueChangesAsServiceTasks enqueues the given analysis tasks.
func enqueueChangesAsServiceTasks(ctx context.Context, tasks []common.AnalysisTask) error {
	for _, task := range tasks {
		// TODO(emso): Improve this encoding.
		u := url.Values{}
		u.Set("Context", task.Context.String())
		c := task.GerritChange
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
	if err := datastore.Get(ctx, key, e); err != nil {
		if err == datastore.ErrNoSuchEntity {
			log.Infof(ctx, "Found no previous entry for id:%s", id)
			e.Instance = instance
			e.Project = project
			return e, nil
		}
		return e, err
	}
	return e, nil
}

// composeChangesQueryURL composes the URL used to query Gerrit for updated
// changes after a given timestamps.
func composeChangesQueryURL(p *GerritProject, s int) string {
	// Using url.Values for additional options which appear at the end and for
	// which order is not important. The query string should appear first so that
	// is added manually.
	v := url.Values{}
	v.Add("start", strconv.Itoa(s))
	v.Add("o", "CURRENT_REVISION")
	v.Add("o", "CURRENT_FILES")
	return fmt.Sprintf("%s/changes/?q=project:%s+after:\"%s\"&%s",
		p.Instance, url.QueryEscape(p.Project),
		url.QueryEscape(p.LastPoll.Format(timeStampLayout)),
		v.Encode())
}

// filterOutSeenChanges filters out any overlap from this and the previous poll,
// using the revision last seen in the last poll. The given list of changes is
// assumed to be sorted and non-empty and the same is is true for the returned list.
func filterOutSeenChanges(changes []gerrit.ChangeInfo, poll *GerritProject) []gerrit.ChangeInfo {
	// If no previous seen change, nothing to compare to.
	if len(poll.LastChangeID) == 0 {
		return changes
	}
	for i := 0; i < len(changes); i++ {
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
	if _, err := datastore.Put(ctx, key, p); err != nil {
		return err
	}
	return nil
}

// gerritProjectID constructs the ID used to store information about
// a Gerrit instance and project.
func gerritProjectID(instance, project string) string {
	return fmt.Sprintf("gerrit:%s:%s", instance, project)
}
