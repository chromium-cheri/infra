// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth/realms"
)

const indexFieldsHashVersion = "v1"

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

	hasher := sha1.New()
	fmt.Fprintf(hasher, "%q:%q\n", "$version", indexFieldsHashVersion)
	keys := make([]string, len(opts.IndexFields))
	for k := range opts.IndexFields {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	opts.IndexFields = maps.Clone(opts.IndexFields)
	for _, key := range keys {
		value := opts.IndexFields[key]

		if strings.HasPrefix(key, "$") {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: starts with $", key))
		}
		if strings.HasPrefix(key, "__") {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: starts with __", key))
		}
		if key == opts.PBField {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: equals PBField", key))
		}
		if value.f == nil {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: func is nil", key))
		}
		if key == "realm" && value.d != stringT {
			panic(fmt.Sprintf("pbstore.MustNew(opts.IndexFields[%q]): invalid field: realm func must return string", key))
		}

		fmt.Fprintf(hasher, "%q:%q\n", key, value.d)
	}

	if perc := opts.MigrationOptions.ACLLogOnlyPercent; perc < 0 {
		panic(fmt.Sprintf("pbstore.MustNew(opts.MigrationOptions.ACLLogOnlyPercent): values < 0 not allowed: got %d", perc))
	} else if perc > 100 {
		panic(fmt.Sprintf("pbstore.MustNew(opts.MigrationOptions.ACLLogOnlyPercent): values > 100 not allowed: got %d", perc))
	}

	permMap := make(map[PermissionType]map[realms.Permission]struct{})
	needPostFilter := false

	// populatePerms populates permMap from a set of base permissions, followed by
	// a list of alternate sets.
	//
	// The base permissions are always opts.Permissions[pt].
	//
	// If the base permission set is empty, this will pick the first non-empty
	// alternate.
	//
	// Alternates may be a fusion of multiple permission lists, which is why it's
	// a variadic argument of double slices.
	populatePerms := func(pt PermissionType, alternates ...[][]realms.Permission) {
		if base, ok := opts.Permissions[pt]; ok {
			if len(base) == 0 {
				return
			}
			toAdd := make(map[realms.Permission]struct{}, len(base))
			for _, p := range base {
				toAdd[p] = struct{}{}
			}
			permMap[pt] = toAdd
			return
		}

		for _, group := range alternates {
			toAdd := make(map[realms.Permission]struct{})
			for _, slc := range group {
				for i, p := range slc {
					if p.Name() == "" {
						panic(fmt.Sprintf("pbstore.MustNew(Permissions[%s][%d]): Invalid permission: empty", pt, i))
					}
					toAdd[p] = struct{}{}
				}
			}
			if len(toAdd) > 0 {
				permMap[pt] = toAdd
				return
			}
		}
	}

	if opts.Permissions != nil {
		for pt := range opts.Permissions {
			if !pt.Valid() {
				panic(fmt.Sprintf("pbstore.MustNew(Permissions[%s]): Invalid permission type", pt))
			}
		}

		// ReadPermission -> ReadPermission
		populatePerms(ReadPermission)

		// WritePermission -> WritePermission
		populatePerms(WritePermission)

		// DeletePermission -> DeletePermission
		// OR								-> WritePermission
		populatePerms(
			DeletePermission,
			[][]realms.Permission{opts.Permissions[WritePermission]},
		)

		// RemovePermission -> RemovePermission
		// OR								-> DeletePermission
		// OR								-> ReadPermission+WritePermission
		populatePerms(
			RemovePermission,
			[][]realms.Permission{
				opts.Permissions[DeletePermission],
			},
			[][]realms.Permission{
				opts.Permissions[ReadPermission],
				opts.Permissions[WritePermission],
			})

		// UpdatePermission -> UpdatePermission
		// OR								-> ReadPermission+WritePermission
		populatePerms(
			UpdatePermission,
			[][]realms.Permission{
				opts.Permissions[ReadPermission],
				opts.Permissions[WritePermission],
			})

		// CreatePermission -> CreatePermission
		// OR               -> WritePermission
		populatePerms(
			CreatePermission,
			[][]realms.Permission{
				opts.Permissions[WritePermission],
			})

		// QueryPermission -> QueryPermission
		// OR               -> ReadPermission
		populatePerms(
			QueryPermission,
			[][]realms.Permission{
				opts.Permissions[ReadPermission],
			})

		needPostFilter = !maps.Equal(permMap[QueryPermission], permMap[ReadPermission])
	}
	opts.Permissions = nil

	return &pbstore[M, ID]{
		opts,
		false,
		permMap,
		needPostFilter,
		hex.EncodeToString(hasher.Sum()),
	}
}

type MigrationOptions struct {
	// ACLLogOnlyPercent is the percentage that ACL violations will be logged
	// instead of being returned as errors.
	//
	// At 0 (the default), all ACL violations are logged.
	ACLLogOnlyPercent int

	// AllowFilterUnknownFields, if set, will make CheckFilter ignore
	// Query keys which aren't part of IndexFields.
	AllowFilterUnknownFields bool

	// AllowFilterWrongTypes, if set, will make Query/FilterAll/Page not reject
	// Filters containing Query values which disagree with the types in
	// IndexFields.
	AllowFilterIncorrectTypes bool

	// FilterIgnoreReadPermission causes Query/FilterAll/Page permissions to
	// never do a post-Query with ReadPermission.
	//
	// This means that if an identity has QueryPermission, but not ReadPermission
	// for a given resource, they will be able to read it via
	// Query/FilterAll/Page, but not via a direct Get operation.
	//
	// This indicates misconfigured ACLs - PBStore instances with
	// a QueryPermission configured separately from a ReadPermission MUST grant
	// both permissions to users. Otherwise, if QueryPermission and
	// ReadPermission are identical, there will not be a separate post-Query
	// check.
	FilterIgnoreReadPermission bool
}

type IndexableData interface {
	string | int | []byte | []string | []int | [][]byte
}

type IndexFunc[M proto.Message] struct {
	f func(M) any
	// whole return type
	d reflect.Type
	// element return type (same as d if isSlice is false)
	de reflect.Type
	// true for types which are []X (but not []byte)
	isSlice bool
}

func (fn IndexFunc[M]) propertyData(msg M) datastore.PropertyData {
	dat := fn.f(msg)
	if fn.isSlice {
		v := reflect.ValueOf(dat)
		ret := make(datastore.PropertySlice, v.Len())
		for i := range v.Len() {
			ret[i] = datastore.MkProperty(v.Index(i).Interface())
		}
		return ret
	}
	return datastore.MkProperty(dat)
}

func (fn IndexFunc[M]) checkType(val any) bool {
	return reflect.TypeOf(val) == fn.de
}

var byteSliceT = reflect.TypeFor[[]byte]()
var stringT = reflect.TypeFor[string]()

func InFn[M proto.Message, D IndexableData](fn func(M) D) IndexFunc[M] {
	d := reflect.TypeFor[D]()
	de := d
	isSlice := false
	if d.Kind() == reflect.Slice && d != byteSliceT {
		de = d.Elem()
		isSlice = true
	}
	return IndexFunc[M]{func(msg M) any { return fn(msg) }, d, de, isSlice}
}

type Options[M proto.Message, ID string | int] struct {
	// GetID returns the datastore ID to use for a given M.
	//
	// NOTE: You SHOULD ideally implement GetID so that it returns a value which
	// INCLUDES the realm. This prevents possible cross-contamination between
	// realms into a global namespace.
	//
	// TODO: Have an affordance to use datastore namespaces for realms?
	GetID func(msg M) ID

	// SetID assigns `id` into an empty M (for `keysOnly` Query/Page).
	SetID func(msg M, id ID)

	// IndexFields is the list of searchable fields which the datastore will make
	// available.
	//
	// Each function should evaluate `msg` and return any appropriate value(s).
	//
	// This MUST NOT contain keys which start with "$" or which start with "__".
	//
	// If this contains the key "realm", it must return a string.
	IndexFields map[string]IndexFunc[M]

	// (optional) Permission needed for various operations.
	//
	// The 'core' permission types are:
	//   * ReadPermission - applies to Query/Page/Get/Exists
	//   * WritePermission - applies to Put/Create
	//
	// You can also directly set:
	//   * QueryPermission - See documentation on PBStore.Query for details.
	//   * CreatePermission - Overrides WritePermission for Create
	//   * UpdatePermission - Overrides ReadPermission+WritePermission for Update
	//   * DeletePermission - Overrides WritePermission for Delete
	//   * RemovePermission - Overrides DeletePermission or ReadPermission+WritePermission
	//												for Remove.
	Permissions map[PermissionType][]realms.Permission

	// (optional) PermissionAttrs, if supplied, allows you to supply realms.Attrs
	// computed from the message for permission check calls.
	//
	// NOTE: This WILL NOT be called for QueryPermission, so do not make
	// conditional bindings for QueryPermission.
	//
	// See documentation on Query for how its permission checks work.
	PermissionAttrs func(msg M) realms.Attrs

	// (optional) Knobs to turn during migration to this library.
	//
	// Can be updated at runtime with SetMigrationOptions.
	MigrationOptions MigrationOptions

	// (optional) Validate will be called prior to writing M to the datastore.
	//
	// The Validate MUST NOT mutate `msg`, but this is not enforced.
	// Mutating `msg` is _undefined behavior_.
	// Don't do it.
	Validate func(msg M) error

	// (optional) Kind is the datastore entity kind to use.
	//
	// If blank, this is `M.ProtoReflect().Descriptor().Name()`.
	Kind string

	// (optional) PBField, if set, sets the datastore field name which holds the
	// encoded protobuf data.
	//
	// It is not allowed to have this be the same as a key in IndexFields or
	// "realm".
	//
	// If blank, this is `M.ProtoReflect().Descriptor().Name()`.
	PBField string
}

type PBStore[M proto.Message, ID string | int] interface {
	// GetMulti retrieves multiple messages from the datastore with the given IDs.
	//
	// Permission:
	//
	// Requires ReadPermission in ALL _retrieved_ messages.
	//
	// If the permission is lacking in ANY message, NO messages are returned and
	// all errors will be PermissionDenied.
	GetMulti(ctx context.Context, ids []ID) ([]M, IndexedError)

	// Get is GetMulti, but for a single message.
	Get(ctx context.Context, id ID) (M, error)

	// ExistsMulti checks the existence of multiple messages in the datastore with
	// the given IDs.
	//
	// NOTE: This is NOT more efficient than GetMulti - it just provides a more
	// convenient API. We still have to fetch the underlying messages to check
	// their realms.
	//
	// Permission: Same as GetMulti.
	ExistsMulti(ctx context.Context, ids []ID) (ExistsResult, IndexedError)

	// Exists is ExistsMulti, but for a single id.
	Exists(ctx context.Context, id ID) (bool, error)

	// Create writes `msgs` to the datastore, but only if the datastore does not
	// already contain `msgs`.
	//
	// If ANY messages already exists, this does NOT do any writes.
	//
	// Requires that `ctx` already be in a transaction. For migration of existing
	// unsafe code, use Unsafe() to get a PBField which will skip this check.
	//
	// Permission:
	//
	// Requires CreatePermission in _provided_ messages.
	//
	// Note that ideally GetID/SetID should include an id which reflects the realm
	// of the message, in order to prevent possible cross-contamination of
	// messages between realms. CreatePermission defaults to WritePermission if
	// not specified in Options.
	CreateMulti(ctx context.Context, msgs []M) IndexedError

	// Create is CreateMulti but for a single message.
	Create(ctx context.Context, msg M) error

	// UpdateMulti writes `msgs` to the datastore, but only if the datastore
	// already contains `msgs`.
	//
	// If ANY messages doesn't exist, this does NOT do any writes.
	//
	// Requires that `ctx` already be in a transaction. For migration of existing
	// unsafe code, use Unsafe() to get a PBField which will skip this check.
	//
	// Permission:
	//
	// Requires UpdatePermission in _provided_ messages AND in _existing_
	// messages.
	UpdateMulti(ctx context.Context, msgs []M) IndexedError

	// Update is UpdateMulti but for a single message.
	Update(ctx context.Context, msg M) error

	// PutMulti unconditionally writes `msgs` to the datastore.
	//
	// Permission:
	//
	// Requires WritePermission in _provided_ messages.
	//
	// Note that ideally GetID/SetID should include an id which reflects the realm
	// of the message, in order to prevent possible cross-contamination of
	// messages between realms.
	PutMulti(ctx context.Context, msgs []M) IndexedError

	// Put is PutMulti but for a single message.
	Put(ctx context.Context, msg M) error

	// RemoveMulti removes messages with `ids`, but only if the datastore already
	// contains these messages.
	//
	// If ANY messages doesn't exist, this does NOT do any writes.
	//
	// Requires that `ctx` already be in a transaction. For migration of existing
	// unsafe code, use Unsafe() to get a PBField which will skip this check.
	//
	// Permission:
	//
	// Requires RemovePermission in _existing_ messages.
	RemoveMulti(ctx context.Context, ids []ID) IndexedError
	Remove(ctx context.Context, id ID) error

	// DeleteMulti removes messages with `ids` unconditionally.
	//
	// If some messages don't exist, they are ignored.
	//
	// Requires that `ctx` already be in a transaction. For migration of existing
	// unsafe code, use Unsafe() to get a PBField which will skip this check.
	//
	// Permission:
	//
	// Requires DeletePermission in _existing_ messages.
	DeleteMulti(ctx context.Context, ids []ID) IndexedError
	Delete(ctx context.Context, id ID) error

	// Query finds all messages which have ALL the property values in `Query`.
	//
	// By default, the Query will be checked prior to query execution with
	// CheckFilter, but this can be controlled with MigrationOptions.
	//
	// If keysOnly is provided, this will return empty messsages which have had
	// SetID called on them. Depending on the permission checks, this may also use
	// a more-performant query algorithm.
	//
	// Permission:
	//
	// Uses QueryPermission to pre-filter messages to realms in which the current
	// user has this permission unconditionally. Using conditional bindings for
	// QueryPermission will result in the user not seeing any values.
	//
	// Once messages have been retrieved through the query, if QueryPermission
	// does not equal ReadPermission, then an additional in-memory Query will
	// exclude objects that the current user does not have ReadPermission for.
	//
	// NOTE: By default QueryPermission is the same as ReadPermission. This means
	// that if users have conditional ReadPermission bindings, they will not be
	// able to see filtered objects. To remedy this, include a separate
	// QueryPermission which is granted unconditionally to these users, in
	// addition to their conditional ReadPermission bindings.
	//
	// NOTE: If QueryPermission and ReadPermission DO differ, Query will be
	// forced to retrieve the whole message, even for keysOnly queries. In this
	// case it will, however, continue to return 'keysOnly' messages as desciribed
	// above.
	Query(ctx context.Context, q *datastore.Query, cursor string, cb func(msg M, cb datastore.CursorCB) error) error

	// Page returns a page of messages which have ALL the property values in `Query`.
	//
	// See Query().
	Page(ctx context.Context, q *datastore.Query, pageSize int, cursor string) (page []M, newCursorS string, err error)

	// ReadFullQuery returns ALL messages which have ALL the property values in `Query`.
	//
	// NOTE: ReadFullQuery can easily run out of memory. Query and Page are better
	// alternatives.
	//
	// See Query().
	ReadFullQuery(ctx context.Context, q *datastore.Query) ([]M, error)

	// SetMigrationOptions allows changing the migration options for this PBStore.
	//
	// This is NOT goroutine safe, and should be called only global
	// synchronization points (such as in a top module's init() function, main(),
	// etc.)
	SetMigrationOptions(mo MigrationOptions)

	// Return a PBStore where operations no longer require permissions.
	NoPerms() PBStore[M, ID]

	// Return a PBStore where operations no longer check for transactions.
	Unsafe() PBStore[M, ID]
}

type pbstore[M proto.Message, ID string | int] struct {
	Options[M, ID]

	unsafe         bool
	permsMap       map[PermissionType]map[realms.Permission]struct{}
	needPostFilter bool
	indexFieldHash string
}

func (pb *pbstore[M, ID]) SetMigrationOptions(mo MigrationOptions) {
	pb.MigrationOptions = mo
}

func (pb *pbstore[M, ID]) Unsafe() PBStore[M, ID] {
	if pb.unsafe {
		return pb
	}

	retObj := *pb
	retObj.unsafe = true
	return &retObj
}

func (pb *pbstore[M, ID]) checkTransaction(ctx context.Context, opName string) error {
	if pb.unsafe {
		logging.Warningf(
			ctx, "pbstore: unsafe operation: %s.%s performed outside transaction", pb.Kind, opName)
		return nil
	}

	if datastore.CurrentTransaction(ctx) != nil {
		return nil
	}

	return ErrRequiresTransaction
}
