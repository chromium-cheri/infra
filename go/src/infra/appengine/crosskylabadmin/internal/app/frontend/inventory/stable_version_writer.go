// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/grpc/grpcutil"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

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

// SetSatlabStableVersion is not yet implemented, but will delete the stable version entry for satlab devices.
func (is *ServerImpl) DeleteSatlabStableVersion(ctx context.Context, req *fleet.DeleteSatlabStableVersionRequest) (_ *fleet.DeleteSatlabStableVersionResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return nil, status.Error(codes.Unimplemented, "DeleteSatlabStableVersion not yet implemented")
}
