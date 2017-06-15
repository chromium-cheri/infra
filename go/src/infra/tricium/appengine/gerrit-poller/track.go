// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritpoller

import (
	"fmt"
	"time"

	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/build/gerrit"
	"golang.org/x/net/context"

	"google.golang.org/appengine"
)

// GerritProject tracks the last poll of a Gerrit project.
//
// Mutable entity.
// LUCI datastore ID (=string on the form instance:project) field.
type GerritProject struct {
	ID       string `gae:"$id"`
	Instance string
	Project  string
	// Timestamp of last successful poll.
	LastPoll time.Time
}

// GerritChange tracks the last seen revision for a Gerrit change.
//
// Mutable entity.
// LUCI datastore ID (=changeID) and parent (=key to GerritProject entity) fields.
type GerritChange struct {
	ID           string  `gae:"$id"`
	Parent       *ds.Key `gae:"$parent"`
	LastRevision string
}

// updateTracking updates the tracking of the given Gerrit project based on the list of
// updated changes. Returns a list of changes where the tracked revision and the current
// revision differ.
func updateTracking(c context.Context, p *GerritProject, changes []gerrit.ChangeInfo) ([]gerrit.ChangeInfo, error) {
	var diff []gerrit.ChangeInfo
	// Create list of datastore keys.
	pkey := ds.NewKey(c, "GerritProject", p.ID, 0, nil)
	var tc []*GerritChange
	for _, change := range changes {
		tc = append(tc, &GerritChange{ID: change.ChangeID, Parent: pkey})
	}
	// Get list of tracked changes.
	if err := ds.Get(c, tc); err != nil {
		if me, ok := err.(appengine.MultiError); ok {
			for _, merr := range me {
				if merr != nil && merr != ds.ErrNoSuchEntity {
					return diff, err
				}
			}
		} else {
			logging.Errorf(c, "Getting tracked changes failed: %v", err)
			return diff, err
		}
	}
	// TODO(emso): consider depending on the order provided by datastore, that is, depend
	// on keys and values being in the same order from GetMulti.
	// Create map of tracked changes.
	t := map[string]GerritChange{}
	for _, change := range tc {
		if change != nil {
			t[change.ID] = *change
		}
	}
	logging.Debugf(c, "Found the following tracked changes: %v", t)
	// Compare polled changes to tracked changes, update tracking and add to the
	// diff list when there is an updated revision change.
	var uchanges []*GerritChange
	var dchanges []*GerritChange
	for _, change := range changes {
		tc, ok := t[change.ChangeID]
		switch {
		// For untracked and new/draft, start tracking.
		case !ok && (change.Status == "NEW" || change.Status == "DRAFT"):
			logging.Debugf(c, "Found untracked %s change (%s); tracking.", change.Status, change.ChangeID)
			tc.ID = change.ChangeID
			tc.LastRevision = change.CurrentRevision
			uchanges = append(uchanges, &tc)
			diff = append(diff, change)
		// Untracked and not new/draft, move on to the next change.
		case !ok:
			logging.Debugf(c, "Found untracked %s change (%s); leaving untracked.", change.Status, change.ChangeID)
		// For tracked and merged/abandoned, stop tracking (clean up).
		case change.Status == "MERGED" || change.Status == "ABANDONED":
			logging.Debugf(c, "Found tracked %s change (%s); removing.", change.Status, change.ChangeID)
			// Note that we are only adding keys for entries already present in the
			// datastore to the delete list. That is, we should not get any NoSuchEntity
			// errors.
			dchanges = append(dchanges, &tc)
		// For tracked and unseen revision, update tracking and to diff list.
		case tc.LastRevision != change.CurrentRevision:
			logging.Debugf(c, "Found tracked %s change (%s) with new revision; updating.", change.Status, change.ChangeID)
			tc.LastRevision = change.CurrentRevision
			uchanges = append(uchanges, &tc)
			diff = append(diff, change)
		default:
			logging.Debugf(c, "Found tracked %s change (%s) with no update; leaving as is.", change.Status, change.ChangeID)
		}
	}
	// Update stored data.
	if err := ds.Put(c, uchanges); err != nil {
		return diff, err
	}
	if err := ds.Delete(c, dchanges); err != nil {
		if me, ok := err.(appengine.MultiError); ok {
			for _, merr := range me {
				if merr != ds.ErrNoSuchEntity {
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

// gerritProjectID constructs the ID used to store information about
// a Gerrit instance and project.
func gerritProjectID(instance, project string) string {
	return fmt.Sprintf("%s:%s", instance, project)
}
