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

type Announcement struct {
	ID        int64 `gae:"$id"`
	Retired   bool
	StartTime time.Time
	EndTime   time.Time
	Message   string
	Creator   string
}

type Platform struct {
	ID              int64          `gae:"$id"`
	AnnouncementKey *datastore.Key `gae:"$parent"`
	Name            string
	URLPaths        []string
}

func CreateAnnouncement(c context.Context, message string, creator string, platforms []Platform) (*Announcement, []Platform, error) {
	announcement := Announcement{
		StartTime: time.Now().UTC(),
		Message:   message,
		Creator:   creator,
	}
	logging.Infof(c, "before allocate %v", announcement)
	datastore.AllocateIDs(c, &announcement)
	logging.Infof(c, "after allocate %v", announcement)

	if err := datastore.Put(c, &announcement); err != nil {
		logging.Errorf(c, "error writing announcement to datastore: %s", err)
		return nil, nil, err
	}

	key := datastore.NewKey(c, "Announcement", "", announcement.ID, nil)
	existsResults, err := datastore.Exists(c, key)
	if err != nil {
		logging.Errorf(c, "encountered datastore error: %s", err)
		return nil, nil, err
	}
	logging.Infof(c, "Exists? %v", existsResults)

	for _, platform := range platforms {
		platform.AnnouncementKey = key
		if err := datastore.Put(c, &platform); err != nil {
			logging.Errorf(c, "error writing platforms to datastore: %s", err)
		}
		logging.Infof(c, "platform announcement key %d", platform)
	}

	return &announcement, platforms, nil

}
