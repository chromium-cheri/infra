// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"
)

type Filter map[string][]any

// F is a quick way to generate a Filter for a single property.
func F(prop string, value ...any) Filter {
	return Filter{prop: value}
}

func (pb *pbstore[M, ID]) checkFilter(filter Filter) error {
	for k, v := range filter {
		if k == "realm" {
			return errors.New("`realm` is invalid filter key")
		}
		if len(v) > 0 {
			if _, err := datastore.PropertyTypeOf(v[0], true); err != nil {
				return errors.Reason("filter key %q: %s", k, err).Err()
			}
		}
		if _, ok := pb.IndexFields[k]; !ok {
			return errors.Reason("filter key %q: not allowed for this type", k).Err()
		}
	}
	return nil
}

func (pb *pbstore[M, ID]) Page(ctx context.Context, filter Filter, pageSize int, cursor string, keysOnly bool) (page []M, newCursorS string, err error) {
	defer func() { err = errors.Annotate(err, "%T.Filter", pb).Err() }()

	err = pb.filter(ctx, filter, cursor, keysOnly, func(msg M, cb datastore.CursorCB) (err error) {
		page = append(page, msg)
		if len(page) >= pageSize {
			var newCursor datastore.Cursor
			if newCursor, err = cb(); err == nil {
				newCursorS = newCursor.String()
				err = datastore.Stop
			}
		}
		return
	})

	return
}

func (pb *pbstore[M, ID]) FilterAll(ctx context.Context, filter Filter, keysOnly bool) (msgs []M, err error) {
	defer func() { err = errors.Annotate(err, "%T.FilterAll", pb).Err() }()
	err = pb.filter(ctx, filter, "", keysOnly, func(msg M, cb datastore.CursorCB) error {
		msgs = append(msgs, msg)
		return nil
	})
	return
}

func (pb *pbstore[M, ID]) Filter(ctx context.Context, filter Filter, cursor string, keysOnly bool, cb func(msg M, cb datastore.CursorCB) error) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Filter", pb).Err() }()
	return pb.filter(ctx, filter, cursor, keysOnly, cb)
}

func (pb *pbstore[M, ID]) filter(ctx context.Context, filter Filter, cursor string, keysOnly bool, cb func(msg M, cb datastore.CursorCB) error) (err error) {
	if err = pb.checkFilter(filter); err != nil {
		return
	}

	base := datastore.NewQuery(pb.Kind).KeysOnly(keysOnly).FirestoreMode(true)
	for prop, values := range filter {
		for _, value := range values {
			base = base.Eq(prop, value)
		}
	}

	innerCb := func(pm datastore.PropertyMap, cursorCB datastore.CursorCB) (err error) {
		msg := pb.newMsg()
		if keysOnly {
			keyI, ok := pm.GetMeta("key")
			if !ok {
				return errors.New("impossible: no key returned from query")
			}
			key := keyI.(*datastore.Key)
			var idAny any
			if sID := key.StringID(); sID != "" {
				idAny = sID
			} else {
				idAny = key.IntID()
			}
			pb.SetID(msg, idAny.(ID))
		} else {
			msg, err = pb.decodeOne(pm)
			if err != nil {
				return
			}
		}
		return cb(msg, cursorCB)
	}

	filterPerm, isFilterRestricted := pb.getPermission(filterPermission)
	if !isFilterRestricted {
		if cursor != "" {
			cursorI, err := datastore.DecodeCursor(ctx, cursor)
			if err != nil {
				return err
			}
			base = base.Start(cursorI)
		}
		return datastore.Run(ctx, base, innerCb)
	}

	realms, err := auth.QueryRealms(ctx, filterPerm, "", nil)
	if err != nil {
		return err
	}
	queries := make([]*datastore.Query, len(realms))
	for i, realm := range realms {
		queries[i] = base.Eq("realm", realm)
	}
	if cursor != "" {
		var err error
		queries, err = datastore.ApplyCursorString(ctx, queries, cursor)
		if err != nil {
			return err
		}
	}
	return datastore.RunMulti(ctx, queries, innerCb)
}
