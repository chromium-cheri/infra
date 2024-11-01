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
	return pb.deleteMulti(ctx, []ID{id})[0]
}

func (pb *pbstore[M, ID]) DeleteMulti(ctx context.Context, ids []ID) (errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.DeleteMulti", pb).Err()
		}
	}()
	return pb.DeleteMulti(ctx, ids)
}

func (pb *pbstore[M, ID]) deleteMulti(ctx context.Context, ids []ID) (errs []error) {
	errs = make([]error, len(ids))
	var rpcErr error
	defer func() {
		if rpcErr != nil {
			for i := range errs {
				errs[i] = rpcErr
			}
		}
	}()

	keys := pb.keysFromIDs(ctx, ids)
	if pb.isDeleteRestricted() {
		if datastore.CurrentTransaction(ctx) == nil {
			rpcErr = errors.New("permission check requires transaction")
			return
		} else {
			msgs, errs := pb.getMulti(ctx, keys)
			fail := false
			for i, msg := range msgs {
				if errs[i] != nil {
					return errs
				}
				if err := pb.checkPermission(ctx, msg, deletePermission); err != nil {
					fail = true
					errs[i] = err
				}
			}
			if fail {
				return errs
			}
		}
	}

	rpcErr = datastore.Raw(ctx).DeleteMulti(keys, func(idx int, err error) {
		errs[idx] = err
	})
	return errs
}
