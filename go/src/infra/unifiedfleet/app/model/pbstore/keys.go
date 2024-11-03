// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) keysFromIDs(ctx context.Context, ids []ID) []*datastore.Key {
	keys := make([]*datastore.Key, len(ids))
	for i, id := range ids {
		keys[i] = datastore.MakeKey(ctx, pb.Kind, id)
	}
	return keys
}

func (pb *pbstore[M, ID]) keyString(msg M) string {
	return fmt.Sprintf("%s/%s", pb.Kind, pb.GetID(msg))
}

func (pb *pbstore[M, ID]) keysFromMsgs(ctx context.Context, msgs []M, errs *IndexedError) (keys []*datastore.Key) {
	var zeroID ID
	keys = make([]*datastore.Key, len(msgs))
	for i, msg := range msgs {
		id := pb.GetID(msg)
		if id == zeroID {
			errs.Set(i, errors.Reason("GetID(msgs[%d]) returned the zero value", i).Err())
		} else {
			keys[i] = datastore.MakeKey(ctx, pb.Kind, id)
		}
	}
	if *errs != nil {
		keys = nil
	}
	return keys
}
