// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"fmt"
	dashpb "infra/appengine/dashboard/api/dashboard"
	"sync"
	"time"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/clock"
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

// ToProto takes a slice of Platforms that is assumed to belong
// to the Announcement a, and returns a dasphpb.Announcement equivalent.
//
// It returns (aProto, nil) on successful conversion or (nil, err) if there
// was an error while converting timestamps.
func (a *Announcement) ToProto(platforms []*Platform) (*dashpb.Announcement, error) {
	aProto := &dashpb.Announcement{
		Id:             a.ID,
		MessageContent: a.Message,
		Creator:        a.Creator,
		Retired:        a.Retired,
		Platforms:      ConvertPlatforms(platforms),
	}
	endTime, err := ptypes.TimestampProto(a.EndTime)
	if err != nil {
		return nil, fmt.Errorf("invalid time for EndTime - %s", err)
	}
	aProto.EndTime = endTime

	startTime, err := ptypes.TimestampProto(a.StartTime)
	if err != nil {
		return nil, fmt.Errorf("invalid time for StartTime - %s", err)
	}
	aProto.StartTime = startTime

	return aProto, nil

}

// ToProto returns a dasphpb.Platforms equivalent.
func (p *Platform) ToProto() *dashpb.Platform {
	return &dashpb.Platform{
		Name:     p.Name,
		UrlPaths: p.URLPaths,
	}
}

// ConvertPlatforms takes a slice of Platforms and returns equivalent dasphpb.Platforms.
func ConvertPlatforms(platforms []*Platform) (convertedPlatforms []*dashpb.Platform) {
	convertedPlatforms = make([]*dashpb.Platform, len(platforms))
	for i, platform := range platforms {
		convertedPlatforms[i] = platform.ToProto()
	}
	return
}

// TODO(jojwang): update this to return dashpb.Announcement

// CreateLiveAnnouncement takes announcement information and Platforms to build
// an Announcement and adds AnnouncementKeys to all platforms and puts all
// structs in Datastore.
//
// It returns (announcement, nil) on success, and (nil, err) on datastore errors.
func CreateLiveAnnouncement(c context.Context, message, creator string, platforms []*Platform) (*Announcement, error) {
	announcement := &Announcement{
		// datastore will only store timestamps precise to microseconds.
		StartTime: clock.Now(c).UTC().Truncate(time.Microsecond),
		Message:   message,
		Creator:   creator,
	}
	err := datastore.RunInTransaction(c, func(c context.Context) error {
		if err := datastore.Put(c, announcement); err != nil {
			return fmt.Errorf("error writing announcement to datastore - %s", err)
		}

		announcementKey := datastore.NewKey(c, "Announcement", "", announcement.ID, nil)
		for _, platform := range platforms {
			platform.AnnouncementKey = announcementKey
		}

		if err := datastore.Put(c, platforms); err != nil {
			return fmt.Errorf("error writing platforms to datastore - %s", err)
		}
		return nil
	}, nil)
	if err != nil {
		return nil, err
	}
	return announcement, nil
}

// GetLiveAnnouncements returns dashpb.Announcements that are not retired.
// If no platformName is specified, all live Announcements will be returned
// with all child platforms.
// If a platformName is specified, only live Announcements ancestor to the
// platform will be returned and each Announcement.Platforms will only
// hold the specified platform.
//
// It returns (announcements, nil) on success, and (nil, err) on datastore or conversion errors.
func GetLiveAnnouncements(c context.Context, platformName string) ([]*dashpb.Announcement, error) {
	var liveAnns []*Announcement
	annQ := datastore.NewQuery("Announcement").Eq("Retired", false)
	if err := datastore.GetAll(c, annQ, &liveAnns); err != nil {
		return nil, fmt.Errorf("error getting Announcement entities - %s", err)
	}

	platQs := make([]*datastore.Query, len(liveAnns))
	for i, ann := range liveAnns {
		annKey := datastore.NewKey(c, "Announcement", "", ann.ID, nil)
		q := datastore.NewQuery("Platform").Ancestor(annKey)
		if platformName != "" {
			q = q.Eq("Name", platformName)
		}
		platQs[i] = q
	}

	type BundledAnnOrError struct {
		announcement *Announcement
		platforms    []*Platform
		err          error
	}
	results := make([]*BundledAnnOrError, len(liveAnns))
	wg := sync.WaitGroup{}
	for i, q := range platQs {
		wg.Add(1)
		go func(i int, q *datastore.Query) {
			defer wg.Done()
			platforms := []*Platform{}
			err := datastore.GetAll(c, q, &platforms)
			// The process for creating new announcements will not allow
			// an Announcement with no platforms to be created.
			// So if no platforms were found in datastore, there must
			// have been a platformName specified and the current Announcement's
			// platforms does not include the one we are interested in.
			if len(platforms) > 0 {
				results[i] = &BundledAnnOrError{liveAnns[i], platforms, err}
			}
		}(i, q)
	}
	wg.Wait()

	annProtos := make([]*dashpb.Announcement, 0, len(results))
	for _, result := range results {
		if result != nil {
			if result.err != nil {
				return nil, fmt.Errorf("error getting Platform entities - %s", result.err)
			}
			annProto, err := result.announcement.ToProto(result.platforms)
			if err != nil {
				return nil, fmt.Errorf("error converting Announcement - %s", err)
			}
			annProtos = append(annProtos, annProto)
		}
	}
	return annProtos, nil
}

// TODO(jojwang)
// func GetRetiredAnnouncements(offset int) ([]*dashpb.Announcement, error)
// func RetireAnnouncement(announcementId int64) error
