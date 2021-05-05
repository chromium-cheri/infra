// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"

	"go.chromium.org/luci/grpc/prpc"

	kartepb "infra/cros/karte/api"
)

// KarteFrontend is the implementation of kartepb.KarteServer
// used in the application.
type KarteFrontend struct{}

// NewKarteFrontend produces a new Karte frontend.
func NewKarteFrontend() kartepb.KarteServer {
	return &KarteFrontend{}
}

// ListActions lists the actions that Karte knows about.
func (k *KarteFrontend) ListActions(ctx context.Context, req *kartepb.ListActionsRequest) (*kartepb.ListActionsResponse, error) {
	return nil, fmt.Errorf("not implemented")
}

// ListObservations lists the observations that Karte knows about.
func (k *KarteFrontend) ListObservations(context.Context, *kartepb.ListObservationsRequest) (*kartepb.ListObservationsResponse, error) {
	return nil, fmt.Errorf("not implemented")
}

// InstallServices takes a Karte frontend and exposes it to a LUCI prpc.Server.
func InstallServices(srv *prpc.Server) {
	kartepb.RegisterKarteServer(srv, NewKarteFrontend())
	return
}
