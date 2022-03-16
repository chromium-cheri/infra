// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package karte

import (
	"context"

	"go.chromium.org/luci/common/errors"

	kartepb "infra/cros/karte/api"
	kclient "infra/cros/karte/client"
	"infra/cros/recovery/logger/metrics"
)

// Client is a wrapped Karte client that exposes only the metrics.Metrics interface.
type client struct {
	impl kartepb.KarteClient
}

// NewMetrics creates a new metrics client.
func NewMetrics(ctx context.Context, c *kclient.Config, o ...kclient.Option) (metrics.Metrics, error) {
	innerClient, err := kclient.NewClient(ctx, c, o...)
	if err != nil {
		return nil, errors.Annotate(err, "wrap karte client").Err()
	}
	return &client{impl: innerClient}, nil
}

// Create takes a reference to an action, creates the action in Karte, and reseats the action
// reference on success.
func (c *client) Create(ctx context.Context, actionRef **metrics.Action) error {
	if c == nil {
		return errors.Reason("create: client cannot be nil").Err()
	}
	if actionRef == nil {
		return errors.Reason("create: action reference cannot be nil").Err()
	}
	action := *actionRef
	karteResp, err := c.impl.CreateAction(
		ctx,
		&kartepb.CreateActionRequest{
			Action: convertActionToKarteAction(action),
		},
	)
	if err == nil {
		*actionRef = convertKarteActionToAction(karteResp)
	}
	return errors.Annotate(err, "create").Err()
}

// CreateOld creates an action and returns the action that was just created.
// Note that an action contains zero or more observations in it and that observations are not
// separate.
func (c *client) CreateOld(ctx context.Context, action *metrics.Action) (*metrics.Action, error) {
	karteResp, err := c.impl.CreateAction(
		ctx,
		&kartepb.CreateActionRequest{
			Action: convertActionToKarteAction(action),
		},
	)
	if err != nil {
		return nil, errors.Annotate(err, "karte create").Err()
	}
	return convertKarteActionToAction(karteResp), nil
}

// UpdateOld takes an action and updates the entry in the Karte service, the source of truth.
// TODO(gregorynisbet): This implementation is not complete. A metrics action has observations attached to it.
// Updating Karte will require inspecting those observations and potentially updating or replacing them.
func (c *client) UpdateOld(ctx context.Context, action *metrics.Action) (*metrics.Action, error) {
	a := convertActionToKarteAction(action)
	karteResp, err := c.impl.UpdateAction(
		ctx,
		&kartepb.UpdateActionRequest{
			Action:     a,
			UpdateMask: nil,
		},
	)
	if err != nil {
		return nil, errors.Annotate(err, "karte update").Err()
	}
	return convertKarteActionToAction(karteResp), nil
}

// Search takes a query struct and produces a resultset.
func (c *client) SearchOld(ctx context.Context, q *metrics.Query) (*metrics.QueryResult, error) {
	panic("not implemented")
}
