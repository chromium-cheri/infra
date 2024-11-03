// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"
	"maps"

	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"
)

type Filter map[string][]any

// F is a quick way to generate a Filter for a single property.
func F(prop string, value ...any) Filter {
	return Filter{prop: value}
}

func (pb *pbstore[M, ID]) CheckFilter(ctx context.Context, filter Filter) error {
	for k, v := range filter {
		if k == "realm" {
			return errors.New("`realm` is invalid filter key")
		}
		fn, ok := pb.IndexFields[k]
		if !ok {
			if pb.MigrationOptions.AllowFilterUnknownFields {
				// TODO: log
				continue
			}
			return errors.Reason("filter key %q: not allowed for this proto message", k).Err()
		}
		if len(v) > 0 {
			if !fn.checkType(v[0]) {
				if pb.MigrationOptions.AllowFilterIncorrectTypes {
					// TODO: log
					continue
				}
				return errors.Reason(
					"filter key %q: wrong value type (got %T, expected %q)", k, v, fn.de).Err()
			}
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
	if err = pb.CheckFilter(ctx, filter); err != nil {
		return
	}

	base := datastore.NewQuery(pb.Kind).KeysOnly(keysOnly).FirestoreMode(true)
	for prop, values := range filter {
		for _, value := range values {
			base = base.Eq(prop, value)
		}
	}

	filterPerms := pb.permsMap[FilterPermission]
	readPerms := pb.permsMap[ReadPermission]
	needPostFilter := (!pb.MigrationOptions.FilterIgnoreReadPermission &&
		!maps.Equal(filterPerms, readPerms))

	if !needPostFilter && keysOnly {
		base = base.KeysOnly(true)
	}

	innerCb := func(pm datastore.PropertyMap, cursorCB datastore.CursorCB) (err error) {
		var msg M
		if needPostFilter || !keysOnly {
			msg, err = pb.decodeOne(pm)
			if err != nil {
				return
			}
			if needPostFilter {
				if pb.checkPermissions(ctx, msg, readPerms) != nil {
					// We have a separate set of read permissions from filter permissions.
					// Check them against the retrieved message.
					return nil
				}
			}
		}

		if keysOnly {
			msg = pb.newMsg()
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
		}
		return cb(msg, cursorCB)
	}

	if len(filterPerms) == 0 {
		if cursor != "" {
			cursorI, err := datastore.DecodeCursor(ctx, cursor)
			if err != nil {
				return err
			}
			base = base.Start(cursorI)
		}
		return datastore.Run(ctx, base, innerCb)
	}

	realms := stringset.New(10)
	for perm := range filterPerms {
		realmsSlice, err := auth.QueryRealms(ctx, perm, "", nil)
		if err != nil {
			return err
		}
		realms.AddAll(realmsSlice)
	}

	queries := make([]*datastore.Query, len(realms))
	i := 0
	realms.Iter(func(realm string) bool {
		queries[i] = base.Eq("realm", realm)
		i += 1
		return true
	})
	if cursor != "" {
		var err error
		queries, err = datastore.ApplyCursorString(ctx, queries, cursor)
		if err != nil {
			return err
		}
	}
	return datastore.RunMulti(ctx, queries, innerCb)
}
