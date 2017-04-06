// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"golang.org/x/net/context"

	"infra/appengine/dashboard/api/dashboard"
)

// CreateChopsService takes a Service struct used to hold datastore entities
// and returns ChopsService struct that can be used in the API functions
func CreateChopsService(ctx context.Context, service *Service) (*dashboard.ChopsService, error) {
	chopsService := dashboard.ChopsService{
		Name: service.Name,
		Sla:  service.SLA,
	}
	// TODO(jojwang): call a CreateIncident() for every ServiceIncident that
	// GetServiceIncidents(service.ID) returns, and add the returned
	// Incident to ChopsService.Incidents
	return &chopsService, nil
}
