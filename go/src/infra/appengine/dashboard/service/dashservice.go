// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"golang.org/x/net/context"

	"infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"
)

type dashboardService struct{}

func (s *dashboardService) GetService(ctx context.Context, req *dashboard.GetServiceRequest) (*dashboard.ChopsService, err) {
	service, err := backend.GetService(ctx, req.ServiceName)
	if err != nil {
		return nil, err
	}
	return backend.CreateChopsService(ctx, &service)
}
