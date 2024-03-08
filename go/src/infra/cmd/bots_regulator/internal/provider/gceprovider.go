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
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// gcepClient is the GCE Provider implementation of the Provider interface.
type gcepClient struct {
	// GCE Provider configured PRPC client.
	ic gcepAPI.ConfigurationClient
	// The prefix of the config to update.
	cfID string
}

// NewGCEPClient returns a new gcepClient instance.
func NewGCEPClient(ctx context.Context, host string, cfID string) (*gcepClient, error) {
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
	g := &gcepClient{
		ic:   ic,
		cfID: cfID,
	}
	return g, nil
}

// update updates GCE Provider specified config.
func (g *gcepClient) update(ctx context.Context, cf *gcepAPI.Config) error {
	_, err := g.ic.Update(ctx, &gcepAPI.UpdateRequest{
		Id:     g.cfID,
		Config: cf,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"config", "duts"},
		},
	})
	if err != nil {
		return errors.Annotate(err, "could not UPDATE the config: %s", cf).Err()
	}
	return nil
}

// get gets GCE Provider specified config.
func (g *gcepClient) get(ctx context.Context, configID string) (*gcepAPI.Config, error) {
	res, err := g.ic.Get(ctx, &gcepAPI.GetRequest{
		Id: configID,
	})
	if err != nil {
		return nil, errors.Annotate(err, "could not GET the config: %s", configID).Err()
	}
	return res, nil
}

// UpdateConfig is called as BPI.UpdateConfig and
// is responsible for orchestrating the config update.
func (g *gcepClient) UpdateConfig(ctx context.Context, hns []string) error {
	logging.Infof(ctx, "updateConfig: starting GCEP flow for duts: %v", hns)
	cf, err := g.get(ctx, g.cfID)
	if err != nil {
		return err
	}
	logging.Infof(ctx, "updateConfig: retrieved Config: %v", cf)
	// err = g.update(ctx, cf)
	// if err != nil {
	// 	return err
	// }
	// logging.Infof(ctx, "updateConfig: done for prefix: %s", cf.Prefix)
	return nil
}
