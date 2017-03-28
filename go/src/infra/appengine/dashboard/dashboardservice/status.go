// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servicestatus

import (
	"chr/infra/go/src/infra/appengine/dashboard/api/dashboard"
	"context"

	"google.golang.org/appengine/datastore"
)

type statusService struct{}

func (s *statusService) ListServices(
	c context.Context, req *dashboard.ListServicesRequest) (*dashboard.ListServicesResponse, error) {
	services := datastore.NewQuery("ChopsService")
	return &dashboard.ListServicesResponse{
		Services: services,
	}, nil
}

func (s *statusService) GetService(
	c context.Context, req *dashboard.GetServiceRequest) (*dashboard.ChopsService, error) {
	query := datastore.NewQuery("ChopsService").Filter("Name =", req.ServiceName)
	services := make([]ChopsService)
	if _, err := query.GetAll(c, &results); err != nil {
		// TODO(jojwang): what does api error normally return
		return
	}
	return &dashboard.ChopsService{
		Services: service,
	}, nil
}

func (s *statusService) GetServiceStatus(
	c context.Context, req *dashboard.GetServicStatusRequest) (*dashboard.GetServicStatusResponse, error) {
}

func (s *statusService) ListIncidents(
	c context.Context, req *dashboard.ListIncidentsRequest) (*dashboard.ListIncidentsResponse, error) {
}

func (s *statusService) GetIncident(
	c context.Context, req *dashboard.GetIncidentRequest) (*dashboard.Incident, error) {
}
