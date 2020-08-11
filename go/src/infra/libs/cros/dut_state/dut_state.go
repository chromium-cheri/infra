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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufsProto "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

const defaultState = "needs_repair"

// DUTState represent information what is the state and time when state was updated last time.
type DUTState struct {
	State string
	Time  int64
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

// DUTStateClient holders for UFS client.
type DUTStateClient struct {
	client ufsAPI.FleetClient
}

// ReadState read state from UFS.
//
// If state not exist in the UFS the state will be defalt and time is 0.
func (c *DUTStateClient) ReadState(ctx context.Context, host string) DUTState {
	resourceName := makeUFSResourceName(host)

	log.Printf("Try to read state for %s", host)
	res, err := c.client.GetState(ctx, &ufsAPI.GetStateRequest{
		ResourceName: resourceName,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("State not initialized for %s", host)
		} else {
			log.Printf("Fail to read state for %s", host)
		}
		return DUTState{
			State: defaultState,
		}
	}
	return DUTState{
		State: convertFromUFSState(res.GetState()),
		Time:  res.GetUpdateTime().Seconds,
	}
}

// UpdateState push new DUT state to UFS.
func (c *DUTStateClient) UpdateState(ctx context.Context, host, state string) error {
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

// CreateClient creates UFS client.
func CreateClient(ctx context.Context, o auth.Options, ufsServicePath string, prpcOption *prpc.Options) (*DUTStateClient, error) {
	hc, err := httpClient(ctx, o)
	if err != nil {
		return nil, err
	}
	if prpcOption == nil {
		prpcOption = &prpc.Options{
			UserAgent: "DUTstate/1.0.0",
		}
	}
	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    ufsServicePath,
		Options: prpcOption,
	})
	return &DUTStateClient{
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
