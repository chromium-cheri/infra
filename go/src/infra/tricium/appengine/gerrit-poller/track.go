// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritpoller

import (
	"fmt"
	"time"

	"golang.org/x/build/gerrit"
	"golang.org/x/net/context"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
)

// GerritProject represents the pollers view of a Gerrit project.
//
// This includes data about the last poll; timestamp and last seen change ID of the previous poll.
// Timestamp of last successful poll.
// Datastore key used: instance:project
type GerritProject struct {
	ID       string `datastore:"-"`
	Instance string `datastore:"-"`
	Project  string `datastore:"-"`
	LastPoll time.Time
}

// GerritChange represents the last seen revision for a change in Gerrit.
//
// Stored as a child of GerritProject.
// Datastore key used: changeID
type GerritChange struct {
	ChangeID     string
	LastRevision string
}

// updateTracking updates the tracking of the given Gerrit project based on the list of
// updated changes. Returns a list of changes where the tracked revision and the current
// revision differ.
func updateTracking(ctx context.Context, p *GerritProject, changes []gerrit.ChangeInfo) ([]gerrit.ChangeInfo, error) {
	var diff []gerrit.ChangeInfo
	// Create list of datastore keys.
	pkey := datastore.NewKey(ctx, "GerritProject", p.ID, 0, nil)
	keys := make([]*datastore.Key, len(changes))
	for i, change := range changes {
		keys[i] = datastore.NewKey(ctx, "GerritChange", change.ChangeID, 0, pkey)
	}
	// Get list of tracked changes.
	tc := make([]*GerritChange, len(keys))
	if err := datastore.GetMulti(ctx, keys, tc); err != nil {
		if me, ok := err.(appengine.MultiError); ok {
			for _, merr := range me {
				if merr != nil && merr != datastore.ErrNoSuchEntity {
					return diff, err
				}
			}
		} else {
			log.Infof(ctx, "Getting tracked changes failed: %v", err)
			return diff, err
		}
	}
	// TODO(emso): consider depending on the order provided by datastore, that is, depend
	// on keys and values being in the same order from GetMulti.
	// Create map of tracked changes.
	t := map[string]GerritChange{}
	for _, c := range tc {
		if c != nil {
			t[c.ChangeID] = *c
		}
	}
	log.Infof(ctx, "Found the following tracked changes: %v", t)
	// Compare polled changes to tracked changes, update tracking and add to the
	// diff list when there is an updated revision change.
	var uchanges []*GerritChange
	var ukeys []*datastore.Key
	var dkeys []*datastore.Key
	for _, change := range changes {
		c, ok := t[change.ChangeID]
		key := datastore.NewKey(ctx, "GerritChange", change.ChangeID, 0, pkey)
		switch {
		// For untracked and new/draft, start tracking.
		case !ok && (change.Status == "NEW" || change.Status == "DRAFT"):
			log.Infof(ctx, "Found untracked %s change (%s); tracking.", change.Status, change.ChangeID)
			c.ChangeID = change.ChangeID
			c.LastRevision = change.CurrentRevision
			// The ukeys and uchanges slices must be mutated together.
			ukeys = append(ukeys, key)
			uchanges = append(uchanges, &c)
			diff = append(diff, change)
		// Untracked and not new/draft, move on to the next change.
		case !ok:
			log.Infof(ctx, "Found untracked %s change (%s); leaving untracked.", change.Status, change.ChangeID)
		// For tracked and merged/abandoned, stop tracking (clean up).
		case change.Status == "MERGED" || change.Status == "ABANDONED":
			log.Infof(ctx, "Found tracked %s change (%s); removing.",
				change.Status, change.ChangeID)
			// Note that we are only adding keys for entries already present in the
			// datastore to the delete list. That is, we should not get any NoSuchEntity
			// errors.
			dkeys = append(dkeys, key)
		// For tracked and unseen revision, update tracking and to diff list.
		case c.LastRevision != change.CurrentRevision:
			log.Infof(ctx, "Found tracked %s change (%s) with new revision; updating.", change.Status, change.ChangeID)
			c.LastRevision = change.CurrentRevision
			// The ukeys and uchanges slices must be mutated together.
			ukeys = append(ukeys, key)
			uchanges = append(uchanges, &c)
			diff = append(diff, change)
		default:
			log.Infof(ctx, "Found tracked %s change (%s) with no update; leaving as is.", change.Status, change.ChangeID)
		}
	}
	// Update stored data.
	if _, err := datastore.PutMulti(ctx, ukeys, uchanges); err != nil {
		return diff, err
	}
	if err := datastore.DeleteMulti(ctx, dkeys); err != nil {
		if me, ok := err.(appengine.MultiError); ok {
			for _, merr := range me {
				if merr != datastore.ErrNoSuchEntity {
					// Some error other than entity not found, report.
					return diff, err
				}
			}
		} else {
			return diff, err
		}
	}
	return diff, nil
}

// readProjectData reads stored data for a given Gerrit instance and project.
func readProjectData(ctx context.Context, instance, project string) (*GerritProject, error) {
	id := gerritProjectID(instance, project)
	key := datastore.NewKey(ctx, "GerritProject", id, 0, nil)
	e := new(GerritProject)
	err := datastore.Get(ctx, key, e)
	if err == datastore.ErrNoSuchEntity {
		log.Infof(ctx, "Found no previous entry for id:%s", id)
		err = nil
	}
	e.ID = id
	e.Instance = instance
	e.Project = project
	return e, err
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
	return fmt.Sprintf("%s:%s", instance, project)
}
