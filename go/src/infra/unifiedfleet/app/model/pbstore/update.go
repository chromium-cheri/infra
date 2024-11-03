// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Update(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Update", pb).Err() }()
	return pb.updateMulti(ctx, []M{msg}).AsError()
}

func (pb *pbstore[M, ID]) UpdateMulti(ctx context.Context, msgs []M) (errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.UpdateMulti", pb).Err()
		}
	}()
	return pb.updateMulti(ctx, msgs)
}

func (pb *pbstore[M, ID]) updateMulti(ctx context.Context, msgs []M) (errs IndexedError) {
	pb.checkPermissionsMulti(ctx, msgs, &errs, pb.permsMap[UpdatePermission])
	if errs != nil {
		return
	}

	if errs.SetRPCErr(pb.checkTransaction(ctx, "UpdateMulti")) {
		return
	}

	keys := pb.keysFromMsgs(ctx, msgs, &errs)
	if errs != nil {
		return
	}

	// get the existing messages and check their permissions
	_, errs = pb.getMulti(ctx, keys, UpdatePermission)
	if errs != nil {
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
