// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	"go.chromium.org/luci/grpc/prpc"

	kartepb "infra/cros/karte/api"
)

// karteFrontend is the implementation of kartepb.KarteServer
// used in the application.
type karteFrontend struct{}

// NewKarteFrontend produces a new Karte frontend.
func NewKarteFrontend() kartepb.KarteServer {
	return &karteFrontend{}
}

// ListActions lists the actions that Karte knows about.
func (k *karteFrontend) ListActions(ctx context.Context, req *kartepb.ListActionsRequest) (*kartepb.ListActionsResponse, error) {
	entities, resultTok, err := GetActionEntities(ctx, req.GetPageSize(), req.GetPageToken())
	if err != nil {
		return nil, err
	}
	var actions []*kartepb.Action
	for _, e := range entities {
		actions = append(actions, ConvertActionEntityToAction(e))
	}
	return &kartepb.ListActionsResponse{
		Actions:       actions,
		NextPageToken: resultTok,
	}, nil
}

// ListObservations lists the observations that Karte knows about.
func (k *karteFrontend) ListObservations(ctx context.Context, req *kartepb.ListObservationsRequest) (*kartepb.ListObservationsResponse, error) {
	entities, resultTok, err := GetObservationEntities(ctx, req.GetPageSize(), req.GetPageToken())
	if err != nil {
		return nil, err
	}
	var observations []*kartepb.Observation
	for _, e := range entities {
		observations = append(observations, ConvertObservationEntityToObservation(e))
	}
	return &kartepb.ListObservationsResponse{
		Observations:  observations,
		NextPageToken: resultTok,
	}, nil
}

// InstallServices takes a Karte frontend and exposes it to a LUCI prpc.Server.
func InstallServices(srv *prpc.Server) {
	kartepb.RegisterKarteServer(srv, NewKarteFrontend())
}
