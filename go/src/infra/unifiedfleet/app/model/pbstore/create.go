// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Create(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Create", pb).Err() }()
	return pb.createMulti(ctx, []M{msg}, CreatePermission).AsError()
}

func (pb *pbstore[M, ID]) CreateMulti(ctx context.Context, msgs []M) (errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.CreateMulti", pb).Err()
		}
	}()
	return pb.createMulti(ctx, msgs, CreatePermission)
}

func (pb *pbstore[M, ID]) createMulti(ctx context.Context, msgs []M, pt PermissionType) (errs IndexedError) {
	pb.checkPermissionsMulti(ctx, msgs, &errs, pb.permsMap[CreatePermission])
	if errs != nil {
		return
	}

	if errs.SetRPCErr(pb.checkTransaction(ctx, "CreateMulti")) {
		return
	}

	keys := pb.keysFromMsgs(ctx, msgs, &errs)
	if errs != nil {
		return
	}

	// get the existing messages - we SHOULD see errs entirely populated with
	// ErrNotExist.
	_, errs = pb.noPerms().getMulti(ctx, keys, CreatePermission)
	if !expectAllMissing(&errs, len(msgs)) {
		return
	}

	data := pb.encodeAll(msgs, &errs)
	if errs != nil {
		return
	}

	errs.SetRPCErr(datastore.Raw(ctx).PutMulti(keys, data, func(idx int, key *datastore.Key, err error) {
		// ignore
	}))
	return
}

// expectAllMissing checks that `errs` is entirely populated by `count`
// ErrNoSuchEntity errors.
//
// If `errs` contains an RPCError, returns without modifying errs.
// If any entries are `nil`, replaces them with ErrAlreadyExists.
//
// Returns true iff *errs is now nil.
func expectAllMissing(errs *IndexedError, count int) bool {
	if (*errs)[RPCErrorIndex] != nil {
		return false
	}
	for i := range count {
		err := (*errs)[i]
		if err == datastore.ErrNoSuchEntity {
			// this is good - we want the entities to not exist
			errs.Clear(i)
		} else if err == nil {
			errs.Set(i, ErrAlreadyExists)
		}
	}
	return *errs == nil
}
