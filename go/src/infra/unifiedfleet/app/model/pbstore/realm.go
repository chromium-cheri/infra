// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/realms"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// encodeAttrs encodes an `attrs` as an indexable string.
//
// This needs to be a string instead of []byte so that it can be used in
// projection queries when necessary.
func (pb *pbstore[M, ID]) encodeAttrs(attrs realms.Attrs) string {

}

func (pb *pbstore[M, ID]) checkPermissionsMulti(ctx context.Context, msgs []M, errs *IndexedError, perms map[realms.Permission]struct{}) {
	for i, msg := range msgs {
		err := pb.checkPermissions(ctx, msg, perms)
		if err != nil {
			errs.Set(i, err)
		}
	}
	return
}

func (pb *pbstore[M, ID]) checkPermissions(ctx context.Context, msg M, perms map[realms.Permission]struct{}) (err error) {
	realm := pb.IndexFields["realm"].f(msg).(string)

	defer func() {
		if pb.MigrationOptions.ACLLogOnlyPercent > 0 && err != nil {
			if mathrand.Intn(ctx, 100) < pb.MigrationOptions.ACLLogOnlyPercent {
				// TODO: Throttle this log message to avoid spamming server logs.
				logging.Warningf(ctx, "pbstore: [ACL CHECK FAILED]: Access to %q Permitted Due to MigrationOptions: %s", pb.keyString(msg), err)
				err = nil
			}
		}
	}()

	var attrs realms.Attrs
	if pb.PermissionAttrs != nil {
		attrs = pb.PermissionAttrs(msg)
	}

	for perm := range perms {
		has, err := auth.HasPermission(ctx, perm, realm, attrs)
		if err != nil {
			return status.Errorf(codes.Internal, "Internal Server Error.")
		}
		if !has {
			return status.Errorf(codes.PermissionDenied,
				"user %q does not have permission %q in realm %q", auth.CurrentIdentity(ctx), perm, realm)
		}
	}

	return nil
}

func (pb *pbstore[M, ID]) NoPerms() PBStore[M, ID] {
	return pb.noPerms()
}

func (pb *pbstore[M, ID]) noPerms() *pbstore[M, ID] {
	if pb.permsMap == nil {
		return pb
	}

	retObj := *pb
	retObj.permsMap = nil
	return &retObj
}
