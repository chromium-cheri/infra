// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Put(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Put", pb).Err() }()
	return pb.putMulti(ctx, []M{msg}).AsError()
}

func (pb *pbstore[M, ID]) PutMulti(ctx context.Context, msgs []M) (errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.PutMulti", pb).Err()
		}
	}()
	return pb.putMulti(ctx, msgs)
}

func (pb *pbstore[M, ID]) putMulti(ctx context.Context, msgs []M) (errs IndexedError) {
	pb.checkPermissionsMulti(ctx, msgs, &errs, pb.permsMap[UpdatePermission])
	if errs != nil {
		return
	}

	keys := pb.keysFromMsgs(ctx, msgs, &errs)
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
