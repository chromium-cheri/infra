// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
)

// ConvertAnnouncement takes a backend BundledAnnouncement and returns a
// dasphpb.Announcement equivalent.
//
// It returns (converted, nil) on successful conversion or (nil, err) if there
// was an error while converting timestamps.
func ConvertAnnouncement(c context.Context, bundle backend.BundledAnnouncement) (*dashpb.Announcement, error) {
	announcement := bundle.Announcement
	converted := &dashpb.Announcement{
		Id:             announcement.ID,
		MessageContent: announcement.Message,
		Creator:        announcement.Creator,
		Retired:        announcement.Retired,
		Platforms:      ConvertPlatforms(bundle.Platforms),
	}

	endTime, err := ptypes.TimestampProto(announcement.EndTime)
	if err != nil {
		logging.Errorf(c, "invalid time for EndTime - %s", err)
		return nil, err
	}
	converted.EndTime = endTime

	startTime, err := ptypes.TimestampProto(announcement.StartTime)
	if err != nil {
		logging.Errorf(c, "invalid time for StartTime - %s", err)
		return nil, err
	}
	converted.StartTime = startTime

	return converted, nil
}

// ConvertPlatforms takes a slice of backend Platforms and returns equivalent dasphpb.Platforms.
func ConvertPlatforms(platforms []*backend.Platform) (convertedPlatforms []*dashpb.Platform) {
	convertedPlatforms = make([]*dashpb.Platform, len(platforms))
	for i, platform := range platforms {
		convertedPlatforms[i] = &dashpb.Platform{
			Name:     platform.Name,
			UrlPaths: platform.URLPaths,
		}
	}
	return
}

// IngestPlatforms takes a slice of dashpb.Platforms and returns equivalent backend Platforms.
func IngestPlatforms(platforms []*dashpb.Platform) (ingestedPlatforms []*backend.Platform) {
	ingestedPlatforms = make([]*backend.Platform, len(platforms))
	for i, platform := range platforms {
		ingestedPlatforms[i] = &backend.Platform{
			Name:     platform.Name,
			URLPaths: platform.UrlPaths,
		}
	}
	return
}
