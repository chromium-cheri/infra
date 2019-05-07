// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"

	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO(jojwang): change this to some trooper/chops team level auth group.
const announcementGroup = "chopsdash-access"

type announcementsService struct{}

func (s *announcementsService) CreateLiveAnnouncement(ctx context.Context, req *dashpb.CreateLiveAnnouncementRequest) (*dashpb.CreateLiveAnnouncementResponse, error) {
	ingestedPlatforms := IngestPlatforms(req.Platforms)
	hasPerms, err := auth.IsMember(ctx, authGroup)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to determine membership status - %s", err)
	}
	if !hasPerms {
		return nil, status.Error(codes.Unauthenticated, "caller is not allowed to create announcements")
	}
	userIdentity := auth.CurrentIdentity(ctx)
	creator := userIdentity.Email()
	announcement, err := backend.CreateLiveAnnouncement(ctx, req.MessageContent, creator, ingestedPlatforms)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal, "error storing Announcement to datastore - %s", err)
	}
	annProto, err := announcement.ToProto(ingestedPlatforms)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal, "error converting Announcement - %s", err)
	}
	return &dashpb.CreateLiveAnnouncementResponse{
		Announcement: annProto,
	}, nil
}
