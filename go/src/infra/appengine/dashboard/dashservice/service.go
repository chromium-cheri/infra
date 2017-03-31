// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashservice

import dashapi "infra/appengine/dashboard/api/dashboard"

import (
	"context"
	"log"

	"google.golang.org/appengine/datastore"
)

const (
	// pageSize gives the limit of how many entities should be returned.
	pageSize = 50
)

type dashService struct{}

func (s *dashService) ListServices(
	ctx context.Context, req *dashapi.ListServicesRequest) (*dashapi.ListServicesResponse, error) {
	query := datastore.NewQuery("ChopsService").Limit(pageSize)
	cursor = req.PageToken

	if cursor != "" {
		cursor, err := datastore.DecodeCursor(req.PageToken)
		if err != nil {
			log.Fatalf("Bad cursor %q: %v", req.PageToken, err)
		}
		query = query.Start(cursor)
	}

	var services []dashapi.ChopsService
	var chopsService dashapi.ChopsService
	iterator := query.Run(ctx)
	_, err := iterator.Next(&chopsService)
	for err == nil {
		services = append(services, chopsService)
		_, err = iterator.Next(&chopsService)
	}
	if err != iterator.Done {
		log.Fatalf("Failed fetching results: %v", err)
	}

	nextPageToken, err := iterator.Cursor()
	if err != nil {
		log.Fatalf("Could not retrieve next cursor: %v", err)
	}

	return &dashapi.ListServicesResponse{
		Services:      services,
		NextPageToken: nextPageToken,
	}, nil
}

func (s *dashService) GetService_GetAll(
	ctx context.Context, req *dashapi.GetServiceRequest) (*dashapi.ChopsService, error) {
	query := datastore.NewQuery("ChopsService").Filter("Name =", req.ServiceName)
	var services []dashapi.ChopsService

	if _, err := query.GetAll(ctx, &services); err != nil {
		log.Fatalf("Error while getting datastore entity: %v", err)
		return nil, err
	}
	return &services[0]
}

// Another option for GetService
func (s *dashService) GetService_Run(
	ctx context.Context, req *dashapi.GetServiceRequest) (*dashapi.ChopsService, error) {
	query := datastore.NewQuery("ChopsService").Filter("Name =", req.ServiceName)
	var chopsService dashapi.ChopsService

	iterator := query.Run(ctx)
	_, err := iterator.Next(&chopsService)
	if err != nil || err == datastore.Done {
		log.Fatalf("Error while getting datastore entity: %v", err)
	}
	return &chopsService
}
