// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Get(ctx context.Context, id ID) (ret M, err error) {
	defer func() { err = errors.Annotate(err, "%T.Get", pb).Err() }()
	rets, errs := pb.getMulti(ctx, pb.keysFromIDs(ctx, []ID{id}), ReadPermission)
	if err = errs.AsError(); err != nil {
		return
	}
	return rets[0], nil
}

func (pb *pbstore[M, ID]) GetMulti(ctx context.Context, ids []ID) (msgs []M, errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.GetMulti", pb).Err()
		}
	}()
	return pb.getMulti(ctx, pb.keysFromIDs(ctx, ids), ReadPermission)
}

func (pb *pbstore[M, ID]) getMulti(ctx context.Context, keys []*datastore.Key, pt PermissionType) (msgs []M, errs IndexedError) {
	msgs = make([]M, len(keys))
	rpcErr := datastore.Raw(ctx).GetMulti(keys, nil, func(idx int, pm datastore.PropertyMap, err error) {
		var msg M
		if err == nil {
			msg, err = pb.decodeOne(pm)
		}
		if err == nil {
			err = pb.checkPermissions(ctx, msg, pb.permsMap[pt])
		}
		errs.Set(idx, err)
		msgs[idx] = msg
	})
	errs.SetRPCErr(rpcErr)
	return
}
