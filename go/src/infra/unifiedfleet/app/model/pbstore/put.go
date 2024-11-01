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

func (pb *pbstore[M, ID]) Create(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Create", pb).Err() }()
	return pb.putMulti(ctx, []M{msg}, true, false)[0]
}

func (pb *pbstore[M, ID]) CreateMulti(ctx context.Context, msgs []M) (errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.CreateMulti", pb).Err()
		}
	}()
	return pb.putMulti(ctx, msgs, true, false)
}

func (pb *pbstore[M, ID]) Update(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Update", pb).Err() }()
	return pb.putMulti(ctx, []M{msg}, false, false)[0]
}

func (pb *pbstore[M, ID]) UpdateMulti(ctx context.Context, msgs []M) (errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.UpdateMulti", pb).Err()
		}
	}()
	return pb.putMulti(ctx, msgs, false, false)
}

func (pb *pbstore[M, ID]) UnsafeCreate(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.UnsafeCreate", pb).Err() }()
	return pb.putMulti(ctx, []M{msg}, true, true)[0]
}

func (pb *pbstore[M, ID]) UnsafeCreateMulti(ctx context.Context, msgs []M) (errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.UnsafeCreateMulti", pb).Err()
		}
	}()
	return pb.putMulti(ctx, msgs, true, true)
}

func (pb *pbstore[M, ID]) UnsafeUpdate(ctx context.Context, msg M) (err error) {
	defer func() { err = errors.Annotate(err, "%T.UnsafeUpdate", pb).Err() }()
	return pb.putMulti(ctx, []M{msg}, false, true)[0]
}

func (pb *pbstore[M, ID]) UnsafeUpdateMulti(ctx context.Context, msgs []M) (errs []error) {
	defer func() {
		for i, err := range errs {
			errs[i] = errors.Annotate(err, "%T.UnsafeUpdateMulti", pb).Err()
		}
	}()
	return pb.putMulti(ctx, msgs, false, true)
}

func (pb *pbstore[M, ID]) encodeOne(msg M) (datastore.PropertyMap, error) {
	pm := make(datastore.PropertyMap, len(pb.IndexFields)+1)
	for key, fn := range pb.IndexFields {
		if key == "realm" {
			realm, err := pb.getRealm(msg)
			if err != nil {
				return nil, err
			}
			pm[key] = datastore.MkProperty(realm)
		} else {
			pm[key] = fn(msg)
		}
	}

	if pb.Validate != nil {
		if err := pb.Validate(msg); err != nil {
			return nil, err
		}
	}

	encoded, err := proto.Marshal(msg)
	if err != nil {
		return nil, err
	}

	pm[pb.PBField] = datastore.MkPropertyNI(encoded)
	return pm, nil
}

func (pb *pbstore[M, ID]) putMulti(ctx context.Context, msgs []M, create, skipTxnCheck bool) (errs []error) {
	errs = make([]error, len(msgs))
	var rpcErr error
	defer func() {
		if rpcErr != nil {
			for i := range errs {
				errs[i] = rpcErr
			}
		}
	}()

	// Create and Update must always be run within a transaction because they have
	// to observe the existance of the target message to distinguish between
	// creation and update.
	if !skipTxnCheck && datastore.CurrentTransaction(ctx) == nil {
		rpcErr = errors.New("must be in a transaction")
		return
	}

	var zeroID ID
	keys := make([]*datastore.Key, len(msgs))
	for i, msg := range msgs {
		id := pb.GetID(msg)
		if id == zeroID {
			rpcErr = errors.Reason("GetID(msgs[%d]) returned the zero value", i).Err()
			return
		}
		keys[i] = datastore.MakeKey(ctx, pb.Kind, id)
	}

	// TODO: we err on the side of caution here and bail from the entire
	// operation if we are missing the permission for any msg.
	//
	// TODO: Create/Update permissions are sketchy because in the 'create' case
	// the name AND realm are both derived from the RPC inputs. Ideally the name
	// should be namespaced by realm.
	var currentValues []M
	currentValues, errs = pb.getMulti(ctx, keys)
	failed := false
	for i, curVal := range currentValues {
		if create {
			// err must be ErrNoSuchEntity
			switch errs[i] {
			case datastore.ErrNoSuchEntity:
				// OK
				errs[i] = nil
				// NOTE: Checking the realm in `msgs[i]` is suspect because the RPC
				// caller supplied this value.
				if rpcErr = pb.checkPermission(ctx, msgs[i], createPermission); rpcErr != nil {
					return
				}
			case nil:
				// If the entity already exists, we check that they have create access to
				// it. If they do, we can tell them that the entity doesn't exist,
				// otherwise they just see the permission error.
				if rpcErr = pb.checkPermission(ctx, curVal, createPermission); rpcErr != nil {
					return
				}

				errs[i] = errors.New("entity must not already exist")
				fallthrough
			default:
				failed = true
				continue
			}
		} else {
			switch errs[i] {
			case nil:
				// OK
				if rpcErr = pb.checkPermission(ctx, curVal, updatePermission); rpcErr != nil {
					return
				}
			case datastore.ErrNoSuchEntity:
				// Again, checking msgs[i] isn't great, because this is supplied by the
				// caller.
				if rpcErr = pb.checkPermission(ctx, msgs[i], updatePermission); rpcErr != nil {
					return
				}

				errs[i] = errors.New("entity must already exist")
				fallthrough
			default:
				failed = true
				continue
			}
		}
	}
	if failed {
		return errs
	}

	data := make([]datastore.PropertyMap, len(msgs))
	for i, msg := range msgs {
		pm, err := pb.encodeOne(msg)
		if err != nil {
			rpcErr = err
			return
		}
		data[i] = pm
	}
	rpcErr = datastore.Raw(ctx).PutMulti(keys, data, func(idx int, key *datastore.Key, err error) {
		// ignore
	})
	return errs
}
