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

func (f Filter) ToQuery(kind string) (q *datastore.Query) {
	q = datastore.NewQuery(kind).FirestoreMode(true)
	for prop, values := range f {
		for _, value := range values {
			q = q.Eq(prop, value)
		}
	}
	return q
}

// F is a quick way to generate a Filter for a single property.
func F(prop string, value ...any) Filter {
	return Filter{prop: value}
}

func (pb *pbstore[M, ID]) checkQuery(ctx context.Context, fq *datastore.FinalizedQuery) error {
	if fq.Kind() != pb.Kind {
		return errors.Reason("Kind is incorrect, got %q, expected %q", fq.Kind(), pb.Kind).Err()
	}

	if len(fq.Project()) > 0 {
		return errors.New("PBStore does not support projection queries - use datastore directly.")
	}

	checkProp := func(name string, vals datastore.PropertySlice) error {
		if name == "realm" {
			return errors.New("`realm` is invalid query property - PBStore uses this for ACL enforcement.")
		}

		fn, ok := pb.IndexFields[name]
		if !ok && !pb.MigrationOptions.AllowFilterUnknownFields {
			return errors.Reason("Query property %q: not allowed for this PBStore", name).Err()
		}
		if !pb.MigrationOptions.AllowFilterIncorrectTypes {
			for _, v := range vals {
				if !fn.checkType(v) {
					return errors.Reason(
						"property %q: wrong value type (got %T, expected %q)", name, v, fn.de).Err()
				}
			}
		}
		return nil
	}

	for _, ic := range fq.Orders() {
		if err := checkProp(ic.Property, nil); err != nil {
			return err
		}
	}
	for prop, vals := range fq.EqFilters() {
		if err := checkProp(prop, vals); err != nil {
			return err
		}
	}
	for prop, valGroups := range fq.InFilters() {
		for _, vals := range valGroups {
			if err := checkProp(prop, vals); err != nil {
				return err
			}
		}
	}
	return nil
}

func (pb *pbstore[M, ID]) Page(ctx context.Context, q *datastore.Query, pageSize int, cursor string) (page []M, newCursorS string, err error) {
	defer func() { err = errors.Annotate(err, "%T.Filter", pb).Err() }()

	err = pb.query(ctx, q, cursor, func(msg M, cb datastore.CursorCB) (err error) {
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

func (pb *pbstore[M, ID]) ReadFullQuery(ctx context.Context, q *datastore.Query) (msgs []M, err error) {
	defer func() { err = errors.Annotate(err, "%T.FilterAll", pb).Err() }()
	err = pb.query(ctx, q, "", func(msg M, cb datastore.CursorCB) error {
		msgs = append(msgs, msg)
		return nil
	})
	return
}

func (pb *pbstore[M, ID]) Query(ctx context.Context, q *datastore.Query, cursor string, cb func(msg M, cb datastore.CursorCB) error) (err error) {
	defer func() { err = errors.Annotate(err, "%T.Query", pb).Err() }()
	return pb.query(ctx, q, cursor, cb)
}

func (pb *pbstore[M, ID]) query(ctx context.Context, q *datastore.Query, cursor string, cb func(msg M, cb datastore.CursorCB) error) (err error) {
	base := vq.query.Original()

	filterPerms := pb.permsMap[QueryPermission]
	readPerms := pb.permsMap[ReadPermission]
	needPostFilter := (!pb.MigrationOptions.FilterIgnoreReadPermission &&
		!maps.Equal(filterPerms, readPerms))

	if !needPostFilter && vq.query.KeysOnly() {
		base = base.KeysOnly(true)
	}

	innerCb := func(pm datastore.PropertyMap, cursorCB datastore.CursorCB) (err error) {
		var msg M
		if needPostFilter || !vq.query.KeysOnly() {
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

		if vq.query.KeysOnly() {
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
