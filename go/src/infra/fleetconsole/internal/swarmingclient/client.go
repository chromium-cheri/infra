// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package swarming is the client lib for Swarming.
package swarmingclient

import (
	"context"
	"net"
	"net/http"
	"strconv"

	"go.chromium.org/luci/swarming/client/swarming"
)

const (
	// SwarmingDevURL is the URL of the dev Swarming service.
	SwarmingDevURL = "https://chromeos-swarming.dev.appspot.com"
	// SwarmingProdURL is the URL of the prod Swarming service.
	SwarmingProdURL = "https://chromeos-swarming.appspot.com"
	// SwarmingLeasesPort is the port to use for the Swarming service.
	SwarmingPort = 443
)

// Client is a client for Swarming.
type Client = swarming.Client

// NewClient makes a new client.
func NewClient(ctx context.Context, httpClient *http.Client, hostname string, port int) (Client, error) {
	return swarming.NewClient(ctx, swarming.ClientOptions{
		ServiceURL:          net.JoinHostPort(hostname, strconv.Itoa(port)),
		AuthenticatedClient: httpClient,
	})
}
