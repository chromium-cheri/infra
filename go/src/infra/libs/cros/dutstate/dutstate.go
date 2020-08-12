// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dutstate

import (
	"context"
	"log"
	"net/http"
	"strings"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufsProto "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

const defaultState = "needs_repair"

// Info represent information of the state and last updated time.
type Info struct {
	State string
	Time  int64
}

// representation of ufsAPI.FleetClient
type ufsClient interface {
	GetState(ctx context.Context, req *ufsAPI.GetStateRequest, opts ...grpc.CallOption) (*ufsProto.StateRecord, error)
	UpdateState(ctx context.Context, req *ufsAPI.UpdateStateRequest, opts ...grpc.CallOption) (*ufsProto.StateRecord, error)
}

// Client holders for UFS client.
type Client struct {
	client ufsClient
}

// Read read state from UFS.
//
// If state not exist in the UFS the state will be default and time is 0.
func (c *Client) Read(ctx context.Context, host string) Info {
	resourceName := makeUFSResourceName(host)

	log.Printf("Try to read state for %s", host)
	res, err := c.client.GetState(ctx, &ufsAPI.GetStateRequest{
		ResourceName: resourceName,
	})
	log.Printf("Res %s", res)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("State not initialized for %s", host)
		} else {
			log.Printf("Fail to read state for %s", host)
		}
		return Info{
			State: defaultState,
		}
	}
	return Info{
		State: convertFromUFSState(res.GetState()),
		Time:  res.GetUpdateTime().Seconds,
	}
}

// Update push new DUT state to UFS.
func (c *Client) Update(ctx context.Context, host, state string) error {
	ufsState := convertToUFSState(state)
	resourceName := makeUFSResourceName(host)

	log.Printf("Try to update state %s: %q (%q) ", host, state, ufsState)
	_, err := c.client.UpdateState(ctx, &ufsAPI.UpdateStateRequest{
		State: &ufsProto.StateRecord{
			ResourceName: resourceName,
			State:        ufsState,
		},
	})
	if err != nil {
		log.Printf("Fail to update state %s: %q (%q) ", host, state, ufsState)
		return errors.Annotate(err, "failed to update state for %s in UFS", host).Err()
	}
	return nil
}

// NewClient creates a client to communicate with UFS.
func NewClient(ctx context.Context, o auth.Options, ufsServicePath string, prpcOption *prpc.Options) (*Client, error) {
	hc, err := httpClient(ctx, o)
	if err != nil {
		return nil, err
	}
	// if prpcOption == nil {
	// 	prpcOption = &prpc.Options{
	// 		UserAgent: "DUTstate/1.0.0",
	// 	}
	// }
	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    ufsServicePath,
		Options: prpcOption,
	})
	return &Client{
		client: ufsClient,
	}, nil
}

// httpClient returns an HTTP client with authentication set up.
func httpClient(ctx context.Context, o auth.Options) (*http.Client, error) {
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	c, err := a.Client()
	if err != nil {
		return nil, err
	}
	return c, nil
}

func convertToUFSState(state string) ufsProto.State {
	state = strings.ToLower(state)
	if s, ok := stateToUFS[state]; ok {
		return s
	}
	return ufsProto.State_STATE_UNSPECIFIED
}

func convertFromUFSState(state ufsProto.State) string {
	if s, ok := stateFromUFS[state]; ok {
		return s
	}
	return defaultState
}

func makeUFSResourceName(host string) string {
	return "hosts/" + host
}

var stateToUFS = map[string]ufsProto.State{
	"ready":               ufsProto.State_STATE_SERVING,
	"needs_reset":         ufsProto.State_STATE_NEEDS_RESET,
	"needs_repair":        ufsProto.State_STATE_NEEDS_REPAIR,
	"repair_failed":       ufsProto.State_STATE_REPAIR_FAILED,
	"needs_deploy":        ufsProto.State_STATE_DEPLOYED_PRE_SERVING,
	"needs_manual_repair": ufsProto.State_STATE_DISABLED,
	"manual_repair":       ufsProto.State_STATE_DEPLOYED_TESTING,
	"needs_replacement":   ufsProto.State_STATE_DECOMMISSIONED,
	"reserved":            ufsProto.State_STATE_RESERVED,
}

var stateFromUFS = map[ufsProto.State]string{
	ufsProto.State_STATE_SERVING:              "ready",
	ufsProto.State_STATE_NEEDS_RESET:          "needs_reset",
	ufsProto.State_STATE_NEEDS_REPAIR:         "needs_repair",
	ufsProto.State_STATE_REPAIR_FAILED:        "repair_failed",
	ufsProto.State_STATE_DEPLOYED_PRE_SERVING: "needs_deploy",
	ufsProto.State_STATE_DISABLED:             "needs_manual_repair",
	ufsProto.State_STATE_DEPLOYED_TESTING:     "manual_repair",
	ufsProto.State_STATE_DECOMMISSIONED:       "needs_replacement",
	ufsProto.State_STATE_RESERVED:             "reserved",
}
