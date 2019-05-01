// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
)

// Announcement contains details of an announcement
type Announcement struct {
	ID        int64 `gae:"$id"`
	Retired   bool
	StartTime time.Time
	EndTime   time.Time
	Message   string
	Creator   string
}

// Platform contains information for where and how an ancestor Announcement should be displayed.
type Platform struct {
	ID              int64          `gae:"$id"`
	AnnouncementKey *datastore.Key `gae:"$parent"`
	Name            string
	URLPaths        []string
}

// CreateAnnouncement takes announcement information and Platforms to build
// an Announcement and add Platform.AnnouncementKeys and puts all structs in Datastore.
//
// It returns (announcement, platforms, nil) on success, where the structs
// within announcement and platforms are all in complete final form, (nil, nil, err)
// on datastore errors.
func CreateAnnouncement(c context.Context, message string, creator string, platforms []*Platform) (*Announcement, []*Platform, error) {
	announcement := &Announcement{
		StartTime: time.Now().UTC(),
		Message:   message,
		Creator:   creator,
	}

	err := datastore.RunInTransaction(c, func(c context.Context) error {
		if err := datastore.Put(c, announcement); err != nil {
			logging.Errorf(c, "error writing announcement to datastore: %s", err)
			return err
		}

		announcementKey := datastore.NewKey(c, "Announcement", "", announcement.ID, nil)
		for _, platform := range platforms {
			platform.AnnouncementKey = announcementKey
		}

		if err := datastore.Put(c, platforms); err != nil {
			logging.Errorf(c, "error writing platforms to datastore: %s", err)
			return err
		}
		return nil
	}, nil)
	if err != nil {
		return nil, nil, err
	}

	return announcement, platforms, nil
}
