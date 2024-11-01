// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/protobuf/proto"
)

func (pb *pbstore[M, ID]) Get(ctx context.Context, id ID) (ret M, err error) {
	defer func() { err = errors.Annotate(err, "%T.Get", pb).Err() }()
	rets, errs := pb.getMulti(ctx, pb.keysFromIDs(ctx, []ID{id}))
	if err = errs[0]; err != nil {
		return
	}
	return rets[0], nil
}

func (pb *pbstore[M, ID]) GetMulti(ctx context.Context, ids []ID) (msgs []M, errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.GetMulti", pb).Err()
		}
	}()
	return pb.getMulti(ctx, pb.keysFromIDs(ctx, ids))
}

func (pb *pbstore[M, ID]) decodeOne(pm datastore.PropertyMap) (ret M, err error) {
	defer func() { err = errors.Annotate(err, "PBField %q", pb.PBField).Err() }()

	vals := pm.Slice(pb.PBField)
	if nVals := len(vals); nVals != 1 {
		err = errors.Reason("wrong number of values %d (wanted 1)", nVals).Err()
		return
	}
	val, err := vals[0].Project(datastore.PTBytes)
	if err != nil {
		err = errors.Reason("wrong type %s (wanted PTBytes)", vals[0].Type()).Err()
		return
	}
	ret = pb.newMsg()
	err = proto.Unmarshal(val.([]byte), ret)
	return
}

func (pb *pbstore[M, ID]) getMulti(ctx context.Context, keys []*datastore.Key) ([]M, []error) {
	msgs := make([]M, len(keys))
	errs := make([]error, len(keys))
	rpcErr := datastore.Raw(ctx).GetMulti(keys, nil, func(idx int, pm datastore.PropertyMap, err error) {
		var msg M
		if err == nil {
			msg, err = pb.decodeOne(pm)
		}
		if err == nil {
			err = pb.checkPermission(ctx, msg, getPermission)
		}
		if err != nil {
			errs[idx] = err
		} else {
			msgs[idx] = msg
		}
	})
	if rpcErr != nil {
		for i := range errs {
			errs[i] = rpcErr
		}
	}
	return msgs, errs
}
