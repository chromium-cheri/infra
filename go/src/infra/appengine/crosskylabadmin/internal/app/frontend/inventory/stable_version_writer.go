// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/grpc/grpcutil"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/internal/app/frontend/internal/datastore/stableversion/satlab"
)

// SetSatlabStableVersion updates a satlab stable version.
func (is *ServerImpl) SetSatlabStableVersion(ctx context.Context, req *fleet.SetSatlabStableVersionRequest) (_ *fleet.SetSatlabStableVersionResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	newEntry, err := satlab.MakeSatlabStableVersionEntry(req)
	if err != nil {
		return nil, errors.Annotate(err, "set satlab stable version").Err()
	}

	oldEntry, err := satlab.GetSatlabStableVersionEntryByRawID(ctx, newEntry.ID)
	if datastore.IsErrNoSuchEntity(err) {
		// do nothing
	} else if err != nil {
		return nil, errors.Annotate(err, "set satlab stable version").Err()
	}

	// If our entry is completely new, just write the new record and be done.
	if oldEntry == nil {
		if pErr := satlab.PutSatlabStableVersionEntry(ctx, newEntry); pErr != nil {
			return nil, errors.Annotate(pErr, "set satlab stable version").Err()
		}
		return &fleet.SetSatlabStableVersionResponse{}, nil
	}

	// TODO(gregorynisbet): Replace this with smarter logic to update only the
	// parts of the record that are new instead of replacing the entire thing.
	if pErr := satlab.PutSatlabStableVersionEntry(ctx, newEntry); pErr != nil {
		return nil, errors.Annotate(pErr, "set satlab stable version").Err()
	}
	return &fleet.SetSatlabStableVersionResponse{}, nil
}

// DeleteSatlabStableVersion deletes a satlab stable version entry.
func (is *ServerImpl) DeleteSatlabStableVersion(ctx context.Context, req *fleet.DeleteSatlabStableVersionRequest) (_ *fleet.DeleteSatlabStableVersionResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	var hostname string
	var board string
	var model string
	switch v := req.GetStrategy().(type) {
	case *fleet.DeleteSatlabStableVersionRequest_SatlabHostnameDeletionCriterion:
		hostname = v.SatlabHostnameDeletionCriterion.GetHostname()
	case *fleet.DeleteSatlabStableVersionRequest_SatlabBoardModelDeletionCriterion:
		model = v.SatlabBoardModelDeletionCriterion.GetModel()
		board = v.SatlabBoardModelDeletionCriterion.GetBoard()
	}

	id := satlab.MakeSatlabStableVersionID(hostname, board, model)

	if err := satlab.DeleteSatlabStableVersionEntryByRawID(ctx, id); err != nil {
		return nil, errors.Annotate(err, "delete satlab stable version").Err()
	}
	return &fleet.DeleteSatlabStableVersionResponse{}, nil
}
