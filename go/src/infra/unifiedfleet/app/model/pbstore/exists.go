// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func (pb *pbstore[M, ID]) Exists(ctx context.Context, id ID) (exists bool, err error) {
	defer func() { err = errors.Annotate(err, "%T.Exists", pb).Err() }()
	existsRslt, err := pb.existsMulti(ctx, []ID{id})
	if err != nil {
		return false, err
	}
	return existsRslt.All(), nil
}

func (pb *pbstore[M, ID]) ExistsMulti(ctx context.Context, ids []ID) (exists *datastore.ExistsResult, err error) {
	defer func() { err = errors.Annotate(err, "%T.ExistsMulti", pb).Err() }()
	return pb.existsMulti(ctx, ids)
}

func (pb *pbstore[M, ID]) existsMulti(ctx context.Context, ids []ID) (*datastore.ExistsResult, error) {
	// TODO(iannucci): Expose ways to return ExistsResult without having to use
	// the high-level datastore interface (even though we practically bypass all
	// the fanciness by providing keys directly).
	return datastore.Exists(ctx, pb.keysFromIDs(ctx, ids))
}
