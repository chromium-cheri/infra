// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Remove(ctx context.Context, id ID) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Remove", pb).Err() }()
	return pb.removeMulti(ctx, []ID{id}).AsError()
}

func (pb *pbstore[M, ID]) RemoveMulti(ctx context.Context, ids []ID) (errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.RemoveMulti", pb).Err()
		}
	}()
	return pb.removeMulti(ctx, ids)
}

func (pb *pbstore[M, ID]) removeMulti(ctx context.Context, ids []ID) (errs IndexedError) {
	if errs.SetRPCErr(pb.checkTransaction(ctx, "RemoveMulti")) {
		return
	}

	keys := pb.keysFromIDs(ctx, ids)

	_, errs = pb.getMulti(ctx, keys, RemovePermission)
	// We expect all keys to exist, so this should return nil
	if errs != nil {
		return errs
	}

	errs.SetRPCErr(datastore.Raw(ctx).DeleteMulti(keys, func(idx int, err error) {
		errs.Set(idx, err)
	}))
	return
}
