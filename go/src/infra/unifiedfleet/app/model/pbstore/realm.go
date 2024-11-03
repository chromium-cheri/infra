// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"

	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/realms"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (pb *pbstore[M, ID]) checkPermissionsMulti(ctx context.Context, msgs []M, errs *IndexedError, perms map[realms.Permission]struct{}) {
	for i, msg := range msgs {
		err := pb.checkPermissions(ctx, msg, perms)
		if err != nil {
			errs.Set(i, err)
		}
	}
	return
}

func (pb *pbstore[M, ID]) checkPermissions(ctx context.Context, msg M, perms map[realms.Permission]struct{}) error {
	realm := pb.IndexFields["realm"].f(msg).(string)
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
