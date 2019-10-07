// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"infra/appengine/sheriff-o-matic/som/model/gen"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/timestamp"
	"google.golang.org/appengine"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
)

const (
	bqDatasetID = "events"
	bqTableID   = "annotations"
)

// Currently we only accept linking bugs for chromium and fuchisa.
var validProjects = [2]string{"chromium", "fuchsia"}

// Tree is a tree which sheriff-o-matic receives and groups alerts for.
type Tree struct {
	Name           string   `gae:"$id" json:"name"`
	DisplayName    string   `json:"display_name"`
	AlertStreams   []string `json:"alert_streams,omitempty"`
	BugQueueLabel  string   `json:"bug_queue_label,omitempty"`
	HelpLink       string   `json:"help_link,omitempty"`
	GerritProject  string   `json:"gerrit_project,omitempty"`
	GerritInstance string   `json:"gerrit_instance,omitempty"`
}

// BuildBucketTree holds "tree" information about buildbucket builders.
type BuildBucketTree struct {
	TreeName     string         `json:"tree_name"`
	TreeBuilders []*TreeBuilder `json:"tree_builders"`
}

// TreeBuilder is a builder that belongs to a particular tree or trees.
type TreeBuilder struct {
	Project  string   // buildbucket project name
	Bucket   string   // buildbucket bucket name
	Builders []string // buildbucket builder name
}

// AlertJSON is the JSON blob of an alert for a tree.
type AlertJSON struct {
	ID           string         `gae:"$id" json:"-"`
	Tree         *datastore.Key `gae:"$parent"`
	Date         time.Time
	Contents     []byte `gae:",noindex"`
	Resolved     bool
	AutoResolved bool
	ResolvedDate time.Time
}

// RevisionSummaryJSON is the JSON blob of a RevisionSummary for a tree.
type RevisionSummaryJSON struct {
	ID       string         `gae:"$id" json:"-"`
	Tree     *datastore.Key `gae:"$parent"`
	Date     time.Time
	Contents []byte `gae:",noindex"`
}

// ResolveRequest is the format of the request to resolve alerts.
type ResolveRequest struct {
	Keys     []string `json:"keys"`
	Resolved bool     `json:"resolved"`
}

// ResolveResponse is the format of the response to resolve alerts.
type ResolveResponse struct {
	Tree     string   `json:"tree"`
	Keys     []string `json:"keys"`
	Resolved bool     `json:"resolved"`
}

// Annotation is any information sheriffs want to annotate an alert with. For
// example, a bug where the cause of the alert is being solved.
type Annotation struct {
	Tree             *datastore.Key `gae:"$parent"`
	KeyDigest        string         `gae:"$id"`
	Key              string         `gae:",noindex" json:"key"`
	Bugs             []MonorailBug  `gae:",noindex" json:"bugs"`
	Comments         []Comment      `gae:",noindex" json:"comments"`
	SnoozeTime       int            `json:"snoozeTime"`
	GroupID          string         `gae:",noindex" json:"group_id"`
	ModificationTime time.Time
}

// MonorailBug stores data to differentiate bugs by projects.
type MonorailBug struct {
	BugID     string `json:"id"`        // This should match monorail.Issue.id
	ProjectID string `json:"projectId"` // This should match monorail.Issue.projectId
	InputURL  string `json:"input_url"` // This is used when user adds a bug via URL input
}

// Comment is the format for the data in the Comments property of an Annotation
type Comment struct {
	Text string    `json:"text"`
	User string    `json:"user"`
	Time time.Time `json:"time"`
}

type annotationAdd struct {
	Time     int           `json:"snoozeTime"`
	Bugs     []MonorailBug `json:"bugs"`
	Comments []string      `json:"comments"`
	GroupID  string        `json:"group_id"`
}

type annotationRemove struct {
	Time     bool          `json:"snoozeTime"`
	Bugs     []MonorailBug `json:"bugs"`
	Comments []int         `json:"comments"`
	GroupID  bool          `json:"group_id"`
}

// Parses the url query and reads the numerical string that represents a bug id.
// Returns an empty and error if no bug id is found.
func getBugIDFromURLQuery(query string) (string, error) {
	params, err := url.ParseQuery(query)
	if err == nil {
		if id, ok := params["id"]; ok {
			v, convertionError := strconv.Atoi(id[0])
			if convertionError == nil && v != 0 {
				return id[0], nil
			}
			return "", fmt.Errorf("Cannot convert '%s' to integer", id[0])
		}
	}
	return "", fmt.Errorf("Cannot find bug id from query '%s'", query)
}

// Parses the url path and reads the numerical string that represents a bug id.
// Returns an empty and error if no bug id is found.
func getBugIDFromURLPath(path string) (string, error) {
	bugID := strings.Replace(path, "/", "", -1)
	v, err := strconv.Atoi(bugID)

	if err == nil && v != 0 {
		return bugID, nil
	}
	return "", fmt.Errorf("Cannot convert '%s' to integer", bugID)
}

// Get bugId from both url Path and url Query.
func getBugIDFromURL(path string, query string) (string, error) {
	if bugFromPath, pathError := getBugIDFromURLPath(path); pathError == nil {
		return bugFromPath, nil
	}

	if bugFromQuery, queryError := getBugIDFromURLQuery(query); queryError == nil {
		return bugFromQuery, nil
	}
	return "", fmt.Errorf("Invalid bug input")
}

func isValidProject(project string) bool {
	for _, p := range validProjects {
		if project == p {
			return true
		}
	}
	return false
}

// Extracts the bug id from a URL or return an error.
// We use MonorailBug struct to represent both linking a bug via url or filing a new bug
// via our fileBug ui flow (then link to it).
//
// Only two possible scenarios can happen:
// 1. User links a bug via the "Link Bug" button, this will populate the InputURL.
// 2. User files a bug via the "File Bug" button, this will populate both BugID and ProjectID.
func checkAndGetBug(newBug MonorailBug) (MonorailBug, error) {
	var bug MonorailBug

	if newBug.BugID == "" && newBug.ProjectID == "" {
		// This is the "Link Bug" flow.
		urlBug := newBug.InputURL

		// Check input is in the format <projectId>:<bugId>
		// ex: chromium:1234, fuchsia:1234
		if !strings.HasPrefix(urlBug, "http") {
			fields := strings.Split(urlBug, ":")
			if len(fields) == 2 && isValidProject(fields[0]) {
				v, err := strconv.Atoi(fields[1])
				if err == nil && v != 0 {
					bug = MonorailBug{
						BugID:     fields[1],
						ProjectID: fields[0],
					}
					return bug, nil
				}
			} else {
				return bug, fmt.Errorf("Cannot parse Project ID and Bug ID from input: '%s'. Valid Projects are '%v'",
					urlBug, validProjects)
			}
			urlBug = "https://" + urlBug
		}

		// Check input is a valid bug url.
		// ex: http://fxb/1234, http://bugs.chromium.org/1234
		parsed, parseError := url.Parse(urlBug)
		if parseError != nil {
			return bug, parseError
		}

		switch parsed.Host {
		case "bugs.fuchsia.dev":
			if bugID, err := getBugIDFromURL(parsed.Path, parsed.RawQuery); err == nil {
				bug = MonorailBug{
					BugID:     bugID,
					ProjectID: "fuchsia",
				}
				return bug, nil
			}
			return bug, fmt.Errorf("Cannot find bugId from url: '%s'", newBug.InputURL)
		case "bugs.chromium.org":
			if bugID, err := getBugIDFromURL(parsed.Path, parsed.RawQuery); err == nil {
				bug = MonorailBug{
					BugID:     bugID,
					ProjectID: "chromium",
				}
				return bug, nil
			}
			return bug, fmt.Errorf("Cannot find bugId from url: '%s'", newBug.InputURL)
		case "fxb":
			if bugID, err := getBugIDFromURLPath(parsed.Path); err == nil {
				bug = MonorailBug{
					BugID:     bugID,
					ProjectID: "fuchsia",
				}
				return bug, nil
			}
			return bug, fmt.Errorf("Cannot parse bugId from path: '%s'", parsed.Path)
		case "crbug.com":
			if bugID, err := getBugIDFromURLPath(parsed.Path); err == nil {
				bug = MonorailBug{
					BugID:     bugID,
					ProjectID: "chromium",
				}
				return bug, nil
			}
			return bug, fmt.Errorf("Cannot parse bugId from path: '%s'", parsed.Path)
		default:
			return bug, fmt.Errorf("Invalid bug host: '%s', expect a valid URL", parsed.Host)
		}
	} else {
		// This is the "File Bug" flow.
		// Not doing anything here.
		if v, err := strconv.Atoi(newBug.BugID); err == nil && v != 0 {
			return newBug, nil
		}
		return bug, fmt.Errorf("Invalid id from bug: '%s'", newBug.BugID)
	}
}

func appendToBugList(knownBugs []MonorailBug, newBug MonorailBug) []MonorailBug {
	for _, knownBug := range knownBugs {
		if knownBug.BugID == newBug.BugID && knownBug.ProjectID == newBug.ProjectID {
			return knownBugs
		}
	}
	return append(knownBugs, newBug)
}

func removeFromBugList(knownBugs []MonorailBug, bugToRemove MonorailBug) []MonorailBug {
	for i, knownBug := range knownBugs {
		if knownBug.BugID == bugToRemove.BugID && knownBug.ProjectID == bugToRemove.ProjectID {
			return append(knownBugs[:i], knownBugs[i+1:]...)
		}
	}
	return knownBugs
}

// Add adds some data to an annotation. Returns true if a refresh of annotation
// metadata (currently monorail data) is required, and any errors encountered.
func (a *Annotation) Add(c context.Context, r io.Reader) (bool, error) {
	change := &annotationAdd{}
	needRefresh := false

	err := json.NewDecoder(r).Decode(change)
	if err != nil {
		return needRefresh, err
	}
	for i, bug := range change.Bugs {
		newBug, err := checkAndGetBug(bug)
		if err != nil {
			return needRefresh, err
		}
		change.Bugs[i] = newBug
	}

	modified := false

	if change.Time != 0 {
		a.SnoozeTime = change.Time
		modified = true
	}

	// Check if changed bugs are new, and append to annotation Bugs list.
	if change.Bugs != nil {
		oldBugsCount := len(a.Bugs)
		for _, newBug := range change.Bugs {
			a.Bugs = appendToBugList(a.Bugs, newBug)
		}
		if oldBugsCount != len(a.Bugs) {
			needRefresh = true
			modified = true
		}
	}

	user := auth.CurrentIdentity(c)
	commentTime := clock.Now(c)
	if change.Comments != nil {
		comments := make([]Comment, len(change.Comments))
		for i, c := range change.Comments {
			comments[i].Text = c
			comments[i].User = user.Email()
			comments[i].Time = commentTime
		}

		a.Comments = append(a.Comments, comments...)
		modified = true
	}

	if change.GroupID != "" {
		a.GroupID = change.GroupID
		modified = true
	}

	if modified {
		a.ModificationTime = clock.Now(c)
	}

	evt := createAnnotationEvent(c, a, gen.SOMAnnotationEvent_ADD)
	evt.User = user.Email()
	for _, changedBug := range change.Bugs {
		evt.Bugs = append(evt.Bugs, &gen.SOMAnnotationEvent_MonorailBug{
			BugId:     changedBug.BugID,
			ProjectId: changedBug.ProjectID,
			InputUrl:  changedBug.InputURL,
		})
	}
	if ts, err := intToTimestamp(a.SnoozeTime); err != nil {
		evt.SnoozeTime = ts
	} else {
		logging.Errorf(c, "error getting timestamp proto: %v", err)
	}

	evt.GroupId = change.GroupID

	var ct *timestamp.Timestamp
	if ct, err = ptypes.TimestampProto(commentTime); err != nil {
		logging.Errorf(c, "error getting timestamp proto: %v", err)
	}

	for _, text := range change.Comments {
		evt.Comments = append(evt.Comments, &gen.SOMAnnotationEvent_Comment{
			Text: text,
			Time: ct,
		})
	}

	if err := writeAnnotationEvent(c, evt); err != nil {
		logging.Errorf(c, "error writing annotation event to bigquery: %v", err)
		// Continue. This isn't fatal.
	}

	return needRefresh, nil
}

func intToTimestamp(s int) (*timestamp.Timestamp, error) {
	if s == 0 {
		return nil, fmt.Errorf("Cannot convert 0 to timestamp.Timestamp")
	}

	ret, err := ptypes.TimestampProto(time.Unix(int64(s/1000), 0))
	return ret, err
}

// Remove removes some data to an annotation. Returns if a refreshe of annotation
// metadata (currently monorail data) is required, and any errors encountered.
func (a *Annotation) Remove(c context.Context, r io.Reader) (bool, error) {
	change := &annotationRemove{}

	err := json.NewDecoder(r).Decode(change)
	if err != nil {
		return false, err
	}

	modified := false

	if change.Time {
		a.SnoozeTime = 0
		modified = true
	}

	if change.Bugs != nil {
		for _, bug := range change.Bugs {
			a.Bugs = removeFromBugList(a.Bugs, bug)
		}
		modified = true
	}

	// Client passes in a list of comment indices to delete.
	deletedComments := []Comment{}
	for _, i := range change.Comments {
		if i < 0 || i >= len(a.Comments) {
			return false, errors.New("Invalid comment index")
		}
		deletedComments = append(deletedComments, a.Comments[i])
		a.Comments = append(a.Comments[:i], a.Comments[i+1:]...)
		modified = true
	}

	if change.GroupID {
		a.GroupID = ""
		modified = true
	}

	if modified {
		a.ModificationTime = clock.Now(c)
	}

	user := auth.CurrentIdentity(c)
	evt := createAnnotationEvent(c, a, gen.SOMAnnotationEvent_DELETE)
	evt.User = user.Email()
	for _, changedBug := range change.Bugs {
		evt.Bugs = append(evt.Bugs, &gen.SOMAnnotationEvent_MonorailBug{
			BugId:     changedBug.BugID,
			ProjectId: changedBug.ProjectID,
			InputUrl:  changedBug.InputURL,
		})
	}
	if ts, err := intToTimestamp(a.SnoozeTime); err == nil {
		evt.SnoozeTime = ts
	} else {
		logging.Errorf(c, "error getting timestamp proto: %v", err)
	}

	evt.GroupId = a.GroupID
	for _, comment := range deletedComments {
		if ct, err := ptypes.TimestampProto(comment.Time); err == nil {
			evt.Comments = append(evt.Comments, &gen.SOMAnnotationEvent_Comment{
				Text: comment.Text,
				Time: ct,
			})
		} else {
			logging.Errorf(c, "error getting timestamp proto: %v", err)
		}
	}

	if err := writeAnnotationEvent(c, evt); err != nil {
		logging.Errorf(c, "error writing annotation event to bigquery: %v", err)
		// Continue. This isn't fatal.
	}

	return false, nil
}

func createAnnotationEvent(ctx context.Context, a *Annotation, operation gen.SOMAnnotationEvent_OperationType) *gen.SOMAnnotationEvent {

	evt := &gen.SOMAnnotationEvent{
		AlertKeyDigest: a.KeyDigest,
		AlertKey:       a.Key,
		RequestId:      appengine.RequestID(ctx),
		Operation:      operation,
	}

	if mt, err := ptypes.TimestampProto(a.ModificationTime); err == nil {
		evt.Timestamp = mt
		evt.ModificationTime = mt
	}

	for _, c := range a.Comments {
		if ct, err := ptypes.TimestampProto(c.Time); err == nil {
			evt.Comments = append(evt.Comments, &gen.SOMAnnotationEvent_Comment{
				Text: c.Text,
				Time: ct,
			})
		} else {
			logging.Errorf(ctx, "error getting timestamp proto: %v", err)
		}
	}

	return evt
}

func writeAnnotationEvent(c context.Context, evt *gen.SOMAnnotationEvent) error {
	client, err := bigquery.NewClient(c, info.AppID(c))
	if err != nil {
		return err
	}
	up := bq.NewUploader(c, client, bqDatasetID, bqTableID)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true

	return up.Put(c, evt)
}
