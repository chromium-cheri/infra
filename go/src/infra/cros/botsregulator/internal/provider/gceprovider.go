// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package provider

import (
	"context"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	gcepAPI "go.chromium.org/luci/gce/api/config/v1"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
)

// gcepProvider is the GCE Provider implementation of the Provider interface.
type gcepProvider struct {
	// GCE Provider configured PRPC client.
	ic gcepAPI.ConfigurationClient
	// The prefix of the config to update.
	cfID string
}

// NewGCEPClient returns a new gcepClient instance.
func NewGCEPClient(ctx context.Context, host string, cfID string) (*gcepProvider, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, errors.Annotate(err, "could not create http.RoundTripper").Err()
	}
	ic := gcepAPI.NewConfigurationPRPCClient(&prpc.Client{
		C:    &http.Client{Transport: t},
		Host: host,
		Options: &prpc.Options{
			UserAgent: "bots-regulator/0.1.0",
		},
	})
	g := &gcepProvider{
		ic:   ic,
		cfID: cfID,
	}
	return g, nil
}

// UpdateConfig is called as BPI.UpdateConfig and
// is responsible for orchestrating the config update.
func (g *gcepProvider) UpdateConfig(ctx context.Context, hns []string) error {
	logging.Infof(ctx, "hello from UpdateConfig!")
	return nil
}
