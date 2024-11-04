// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

type ExistsResult struct {
	Missing map[int]bool
	Len     int
}

func (e ExistsResult) Any() bool {
	return len(e.Missing) < e.Len
}

func (e ExistsResult) All() bool {
	return e.Missing == nil
}

func (e *ExistsResult) MarkMissing(idx int) {
	if e.Missing == nil {
		e.Missing = make(map[int]bool)
	}
	e.Missing[idx] = true
}

func (pb *pbstore[M, ID]) Exists(ctx context.Context, id ID) (exists bool, err error) {
	defer func() { err = errors.Annotate(err, "%T.Exists", pb).Err() }()
	existsRslt, errs := pb.existsMulti(ctx, pb.keysFromIDs(ctx, []ID{id}), ReadPermission)
	if err = errs.AsError(); err != nil {
		return
	}
	return existsRslt.All(), nil
}

func (pb *pbstore[M, ID]) ExistsMulti(ctx context.Context, ids []ID) (exists ExistsResult, errs IndexedError) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.ExistsMulti", pb).Err()
		}
	}()
	return pb.existsMulti(ctx, pb.keysFromIDs(ctx, ids), ReadPermission)
}

func (pb *pbstore[M, ID]) existsMulti(ctx context.Context, keys []*datastore.Key, pt PermissionType) (ret ExistsResult, errs IndexedError) {
	ret.Len = len(keys)
	_, errs = pb.getMulti(ctx, keys, pt)
	for i, err := range errs {
		if err == nil {
			// pass
		} else if err == datastore.ErrNoSuchEntity {
			ret.MarkMissing(i)
		} else {
			return
		}
	}
	return
}
