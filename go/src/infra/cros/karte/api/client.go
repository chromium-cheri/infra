// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kartepb

import (
	context "context"

	"go.chromium.org/luci/auth"
	prpc "go.chromium.org/luci/grpc/prpc"
)

// Option is a configuration option. For example `UserAgent(...)` would be
// an option.
type Option func(*config)

// Config stores options needed for the Karte service.
type config struct {
	karteService string
	authOption   auth.Options
	loginMode    auth.LoginMode
	userAgent    string
}

// DefaultConfig supplies default values for configuration settings.
func defaultConfig() *config {
	return &config{
		// TODO(gregorynisbet): Add URL of Karte
		karteService: "",
		loginMode:    auth.SilentLogin,
	}
}

// NewClient creates a new client for the Karte service.
func NewClient(ctx context.Context, o ...Option) (KarteClient, error) {
	c := defaultConfig()
	for _, f := range o {
		f(c)
	}

	a := auth.NewAuthenticator(ctx, c.loginMode, c.authOption)
	hc, err := a.Client()
	if err != nil {
		return nil, err
	}
	return &kartePRPCClient{&prpc.Client{
		C:    hc,
		Host: c.karteService,
		Options: &prpc.Options{
			UserAgent: c.userAgent,
		},
	}}, nil
}
