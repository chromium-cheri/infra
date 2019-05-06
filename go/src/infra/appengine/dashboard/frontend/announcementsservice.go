// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

type announcementsService struct{}

func (s *announcementsService) CreateLiveAnnouncement(ctx context.Context, _ *dashpb.CreateLiveAnnouncementRequest) (*dashpb.CreateLiveAnnouncementResponse, error) {
	ingestedPlatforms := IngestPlatforms(req.Platforms)
	announcement, platforms, err := backend.CreateAnnouncement(ctx, req.MessageContent, ingestedPlatforms)
	if err != nil {
		return nil, grpc.Errorf(
			codes.Internal, "error storing Announcement to datastore - %s", err)
	}
	annProto, err := announcement.ToProto(ctx, platforms)
	if err != nil {
		return nil, grpc.Errorf(
			codes.Internal, "error converting Announcement - %s", err)
	}
	return &dashpb.CreateLiveAnnouncementResponse{
		Announcement: annProto,
	}, nil
}
