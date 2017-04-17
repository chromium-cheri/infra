// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"fmt"
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"

	"golang.org/x/net/context"
)

type dashboardService struct{}

func (s *dashboardService) UpdateOpenIncidents(ctx context.Context, req *dashpb.UpdateOpenIncidentsRequest) (*dashpb.UpdateOpenIncidentsResponse, error) {
	if req.ChopsService == nil {
		return nil, fmt.Errorf("ChopsService field in request %v was empty", req)
	}
	serviceName := req.ChopsService.Name
	if serviceName == "" {
		return nil, fmt.Errorf("Name field in ChopsService %v was empty", req.ChopsService)
	}

	incidentsByID := make(map[string]dashpb.Incident)
	for _, incident := range req.ChopsService.Incidents {
		incidentsByID[incident.Id] = *incident
	}

	dsIncidents, err := backend.GetServiceIncidents(ctx, serviceName, true)
	if err != nil {
		return nil, fmt.Errorf("Error getting ServiceIncidents from datatstore %v", err)
	}
	for _, dsIncident := range dsIncidents {
		id := dsIncident.ID
		if incidentsByID[id] == (dashpb.Incident{}) { // Incident no longer open
			backend.CloseIncident(ctx, id, serviceName)
		} else {
			delete(incidentsByID, id)
		}
	}

	// Add remaining new incidents to datastore
	for id, inc := range incidentsByID {
		err := backend.AddIncident(ctx, id, serviceName, backend.Severity(int(inc.Severity)))
		if err != nil {
			return nil, fmt.Errorf("Error storing new Incident to datastore %v", err)
		}
	}

	return &dashpb.UpdateOpenIncidentsResponse{
		OpenIncidents: req.ChopsService.Incidents,
	}, nil
}
