// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Delete(ctx context.Context, id ID) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Delete", pb).Err() }()
	return pb.deleteMulti(ctx, []ID{id}).AsError()
}

func (pb *pbstore[M, ID]) DeleteMulti(ctx context.Context, ids []ID) (errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.DeleteMulti", pb).Err()
		}
	}()
	return pb.deleteMulti(ctx, ids)
}

func (pb *pbstore[M, ID]) deleteMulti(ctx context.Context, ids []ID) (errs IndexedError) {
	keys := pb.keysFromIDs(ctx, ids)
	if perms := pb.permsMap[DeletePermission]; len(perms) > 0 {
		if errs.SetRPCErr(pb.checkTransaction(ctx, "DeleteMulti")) {
			return
		}

		_, errs = pb.getMulti(ctx, keys, DeletePermission)
		errs.Filter(datastore.ErrNoSuchEntity)
		if errs == nil {
			return
		}
	}

	errs.SetRPCErr(datastore.Raw(ctx).DeleteMulti(keys, func(idx int, err error) {
		errs.Set(idx, err)
	}))
	return
}
