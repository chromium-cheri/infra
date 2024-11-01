// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/realms"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (pb *pbstore[M, ID]) getRealm(msg M) (string, error) {
	data := pb.IndexFields["realm"](msg).Slice()
	if num := len(data); num != 1 {
		return "", errors.Reason(`IndexFields["realm"](msg) returned the wrong number of values %d (expected 1)`, num).Err()
	}
	realm, err := data[0].Project(datastore.PTString)
	if err != nil {
		return "", errors.Reason(`IndexFields["realm"](msg) returned non-string type %s`, data[0].Type()).Err()
	}
	return realm.(string), nil
}

type permissionType int

const (
	getPermission permissionType = iota
	filterPermission
	createPermission
	updatePermission
	deletePermission
)

func (pb *pbstore[M, ID]) getPermission(pt permissionType) (realms.Permission, bool) {
	if pb.Permissions == nil {
		return realms.Permission{}, false
	}

	switch pt {
	case getPermission:
		return pb.Permissions.Get, pb.Permissions.Get.Name() != ""
	case filterPermission:
		return pb.Permissions.Filter, pb.Permissions.Filter.Name() != ""
	case createPermission:
		return pb.Permissions.Create, pb.Permissions.Create.Name() != ""
	case updatePermission:
		return pb.Permissions.Update, pb.Permissions.Update.Name() != ""
	case deletePermission:
		return pb.Permissions.Delete, pb.Permissions.Delete.Name() != ""
	default:
		panic(fmt.Sprintf("invalid permissionType(%d)", pt))
	}
}

func (pb *pbstore[M, ID]) isGetRestricted() bool {
	return pb.Permissions != nil && pb.Permissions.Get.Name() != ""
}

func (pb *pbstore[M, ID]) isFilterRestricted() bool {
	return pb.Permissions != nil && pb.Permissions.Filter.Name() != ""
}

func (pb *pbstore[M, ID]) isCreateRestricted() bool {
	return pb.Permissions != nil && pb.Permissions.Create.Name() != ""
}

func (pb *pbstore[M, ID]) isUpdateRestricted() bool {
	return pb.Permissions != nil && pb.Permissions.Update.Name() != ""
}

func (pb *pbstore[M, ID]) isDeleteRestricted() bool {
	return pb.Permissions != nil && pb.Permissions.Delete.Name() != ""
}

func (pb *pbstore[M, ID]) checkPermission(ctx context.Context, msg M, pt permissionType) error {
	perm, ok := pb.getPermission(pt)
	if !ok {
		return nil
	}

	realm, err := pb.getRealm(msg)
	if err != nil {
		return err
	}

	var has bool
	has, err = auth.HasPermission(ctx, perm, realm, nil)
	if err != nil {
		return status.Errorf(codes.Internal, "Internal Server Error.")
	}
	if !has {
		return status.Errorf(codes.PermissionDenied,
			"user %q does not have permission %q in realm %q", auth.CurrentIdentity(ctx), perm, realm)
	}

	return nil
}

func (pb *pbstore[M, ID]) DropPermissions() PermissionlessPBStore[M, ID] {
	if pb.Permissions == nil {
		return pb
	}

	retObj := *pb
	retObj.Permissions = nil
	return &retObj
}
