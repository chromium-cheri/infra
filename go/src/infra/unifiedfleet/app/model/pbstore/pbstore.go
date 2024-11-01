// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth/realms"
)

func MustNew[M proto.Message, ID string | int](opts Options[M, ID]) PBStore[M, ID] {
	var m M
	if opts.Kind == "" {
		opts.Kind = string(m.ProtoReflect().Descriptor().Name())
	}
	if opts.PBField == "" {
		opts.PBField = string(m.ProtoReflect().Descriptor().Name())
	}

	if opts.GetID == nil {
		panic("pbstore.MustNew(GetID): required")
	}
	if opts.SetID == nil {
		panic("pbstore.MustNew(SetID): required")
	}

	for key, value := range opts.IndexFields {
		if strings.HasPrefix(key, "$") {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: starts with $", key))
		}
		if strings.HasPrefix(key, "__") {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: starts with __", key))
		}
		if key == opts.PBField {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: equals PBField", key))
		}
		if value == nil {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: func is nil", key))
		}
	}

	return &pbstore[M, ID]{opts}
}

// If specified then by default the PBStore will require the current identity
// to have the permission which corresponds to the realm of the affected
// entity.
//
// If a permission is unspecified, then this operation is unrestricted.
//
// TODO: Require all permissions to be set.
//
// TODO: These permissions seem WAY overtuned:
//   - Get should probably be Read
//   - Filter should probably be Read
//   - Create should probably be Write
//   - Update should probably be Read+Write
//
// I suspect that Create/Update is due to the un-namespaced structure of
// resource primary keys - even though resources can belong to different realms,
// they actualy share the same global namespace in the datastore currently
// (hence the difference between Update and Create permissions).
//
// Note that enforcing these permissions requires various operations to be
// executed from within a transaction, because they may need to read before
// writing. Operations which have a permission set, and require a transaction,
// but are called with a non-transactional context will return an error.
//
// Clarification:
//
//   - Get == Read existing
//   - Create == Write non-existing
//   - Update == Overwrite existing
type Permissions struct {
	Get    realms.Permission
	Filter realms.Permission
	Create realms.Permission
	Update realms.Permission
	Delete realms.Permission
}

type Options[M proto.Message, ID string | int] struct {
	// GetID returns the datastore ID to use for a given M.
	GetID func(msg M) ID
	// SetID assigns `id` into an empty M (for keysOnly Filter/List).
	SetID func(msg M, id ID)

	// IndexFields is the list of searchable fields which the datastore will make
	// available.
	//
	// Each function should evaluate `msg` and return any appropriate value(s).
	//
	// This MUST NOT contain keys which start with "$" or which start with "__".
	//
	// If this contains the key "realm", it must return a single property. This
	// will be used by Filter when providing a non-empty set of realms.
	IndexFields map[string]func(msg M) datastore.PropertyData

	// (optional) Permission needed for various operations.
	Permissions *Permissions

	// (optional) Validate will be called prior to writing M to the datastore.
	Validate func(msg M) error

	// (optional) Kind is the datastore entity kind to use.
	//
	// If blank, this is `M.ProtoReflect().Descriptor().Name()`.
	Kind string

	// (optional) PBField, if set, sets the datastore field name which holds the protobuf
	// data.
	//
	// If blank, this is `M.ProtoReflect().Descriptor().Name()`.
	PBField string
}

type PermissionlessPBStore[M proto.Message, ID string | int] interface {
	Get(ctx context.Context, id ID) (M, error)
	GetMulti(ctx context.Context, ids []ID) ([]M, []error)
	Exists(ctx context.Context, id ID) (bool, error)
	ExistsMulti(ctx context.Context, ids []ID) (*datastore.ExistsResult, error)

	Filter(ctx context.Context, filter Filter, cursor string, keysOnly bool, cb func(msg M, cb datastore.CursorCB) error) error
	Page(ctx context.Context, filter Filter, pageSize int, cursor string, keysOnly bool) (page []M, newCursorS string, err error)

	// NOTE: FilterAll can easily run out of memory. Filter and Page are better
	// alternatives.
	FilterAll(ctx context.Context, filter Filter, keysOnly bool) ([]M, error)

	Create(ctx context.Context, msg M) error
	CreateMulti(ctx context.Context, msgs []M) []error

	Update(ctx context.Context, msg M) error
	UpdateMulti(ctx context.Context, msgs []M) []error

	Delete(ctx context.Context, id ID) error
	DeleteMulti(ctx context.Context, ids []ID) []error

	UnsafeCreate(ctx context.Context, msg M) error
	UnsafeCreateMulti(ctx context.Context, msgs []M) []error
	UnsafeUpdate(ctx context.Context, msg M) error
	UnsafeUpdateMulti(ctx context.Context, msgs []M) []error
}

type PBStore[M proto.Message, ID string | int] interface {
	PermissionlessPBStore[M, ID]

	// Return an unrestricted PBStore where operations no longer require
	// permissions.
	DropPermissions() PermissionlessPBStore[M, ID]
}

type pbstore[M proto.Message, ID string | int] struct {
	Options[M, ID]
}

func (pb *pbstore[M, ID]) keysFromIDs(ctx context.Context, ids []ID) []*datastore.Key {
	keys := make([]*datastore.Key, len(ids))
	for i, id := range ids {
		keys[i] = datastore.MakeKey(ctx, pb.Kind, id)
	}
	return keys
}

func (pb *pbstore[M, ID]) newMsg() M {
	return reflect.New(reflect.TypeFor[M]().Elem()).Interface().(M)
}
