// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO(jojwang): change this to some trooper/chops team level auth group.
const announcementGroup = "chopsdash-access"

type announcementsService struct{}

func (s *announcementsService) CreateLiveAnnouncement(ctx context.Context, req *dashpb.CreateLiveAnnouncementRequest) (*dashpb.CreateLiveAnnouncementResponse, error) {
	if len(req.Platforms) > 0 {
		return nil, status.Error(codes.InvalidArgument, "no platforms specified")
	}
	// TODO(jojwang): check platform names are valid
	userIdentity := auth.CurrentIdentity(ctx)
	if userIdentity == identity.AnonymousIdentity {
		return nil, status.Error(codes.Unauthenticated, "user is not logged in")
	}
	hasPerms, err := auth.IsMember(ctx, authGroup)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to determine membership status - %s", err)
	}
	if !hasPerms {
		return nil, status.Error(codes.PermissionDenied, "caller is not allowed to create announcements")
	}
	ingestedPlatforms := IngestPlatforms(req.Platforms)
	announcement, err := backend.CreateLiveAnnouncement(ctx, req.MessageContent, userIdentity.Email(), ingestedPlatforms)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal, "error storing Announcement to datastore - %s", err)
	}
	return &dashpb.CreateLiveAnnouncementResponse{
		Announcement: announcement,
	}, nil
}
