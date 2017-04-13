// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"

	"golang.org/x/net/context"
)

type dashboardService struct{}

func (s *dashboardService) UpdateOpenIncidents(ctx context.Context, req *dashpb.UpdateOpenIncidentsRequest) (*dashpb.UpdateOpenIncidentsResponse, error) {
	// Use data in req to call backend services to update entities in datastore.
	return nil, nil
}

func (s *dashboardService) UpdateIncident(ctx context.Context, req *dashpb.UpdateIncidentRequest) (*dashpb.Incident, error) {
	return nil, nil
}

func (s *dashboardService) CreateIncident(ctx context.Context, req *dashpb.CreateIncidentRequest) (*dashpb.Incident, error) {
	return nil, nil
}

func (s *dashboardService) ListServices(ctx context.Context, req *dashpb.ListServicesRequest) (*dashpb.ListServicesResponse, error) {
	return nil, nil
}

func (s *dashboardService) GetService(ctx context.Context, req *dashpb.GetServiceRequest) (*dashpb.ChopsService, error) {
	return nil, nil
}

func (s *dashboardService) GetServiceStatus(ctx context.Context, req *dashpb.GetServiceStatusRequest) (*dashpb.GetServiceStatusResponse, error) {
	return nil, nil
}

func (s *dashboardService) ListIncidents(ctx context.Context, req *dashpb.ListIncidentsRequest) (*dashpb.ListIncidentsResponse, error) {
	return nil, nil
}

func (s *dashboardService) GetIncident(ctx context.Context, req *dashpb.GetIncidentRequest) (*dashpb.Incident, error) {
	return nil, nil
}
